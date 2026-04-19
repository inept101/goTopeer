package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"gotopeer/chat"
)

// chatMsg is a single line in the message history.
type chatMsg struct {
	from    string // "you", "sys", "err", or peer ID string
	content string
	ts      time.Time
}

// chatEventMsg wraps chat.Event as a tea.Msg so Update can dispatch it.
type chatEventMsg chat.Event

func waitForEvent(events <-chan chat.Event) tea.Cmd {
	return func() tea.Msg {
		return chatEventMsg(<-events)
	}
}

type model struct {
	viewport viewport.Model
	input    textinput.Model
	mgr      *chat.Manager
	messages []chatMsg
	addrs    []string
	ready    bool
	width    int
	height   int
}

// New creates the initial model with startup system messages.
func New(mgr *chat.Manager, addrs []string) model {
	ti := textinput.New()
	ti.Placeholder = "type a message or /help"
	ti.Focus()
	ti.CharLimit = 1000

	m := model{input: ti, mgr: mgr, addrs: addrs}

	now := time.Now()
	m = m.appendMsg(chatMsg{"sys", "p2p-chat ready — share your address with a peer to start chatting", now})
	for _, addr := range addrs {
		m = m.appendMsg(chatMsg{"sys", "listen: " + addr, now})
	}
	m = m.appendMsg(chatMsg{"sys", "LAN peers discovered automatically via mDNS", now})
	m = m.appendMsg(chatMsg{"sys", "/help for commands", now})

	return m
}

func (m model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, waitForEvent(m.mgr.Events))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		vpH := msg.Height - 4 // header + divider + input + hints
		if vpH < 1 {
			vpH = 1
		}
		if !m.ready {
			m.viewport = viewport.New(msg.Width, vpH)
			m.viewport.SetContent(m.renderMessages())
			m.viewport.GotoBottom()
			m.input.Width = msg.Width - 3
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = vpH
			m.input.Width = msg.Width - 3
		}

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEnter:
			val := strings.TrimSpace(m.input.Value())
			m.input.Reset()
			if val == "" {
				break
			}
			// quit shortcut
			if val == "/quit" || val == "/exit" || val == "/q" {
				return m, tea.Quit
			}
			if strings.HasPrefix(val, "/") {
				m = m.handleCommand(val)
			} else {
				if err := m.mgr.Send(val); err != nil {
					m = m.appendMsg(chatMsg{"err", err.Error(), time.Now()})
				} else {
					m = m.appendMsg(chatMsg{"you", val, time.Now()})
				}
			}
		}

	case chatEventMsg:
		m = m.handleEvent(chat.Event(msg))
		cmds = append(cmds, waitForEvent(m.mgr.Events))
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)
	m.input, cmd = m.input.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m model) handleCommand(input string) model {
	parts := strings.Fields(input)
	switch parts[0] {
	case "/help":
		m = m.sys("/connect <multiaddr>  connect to a peer by address")
		m = m.sys("/peers               list connected peers")
		m = m.sys("/address             show your listen addresses")
		m = m.sys("/quit  or  ctrl+c    exit")
	case "/connect":
		if len(parts) < 2 {
			m = m.sys("usage: /connect <multiaddr>")
		} else {
			addr := parts[1]
			m = m.sys("connecting to " + addr + "…")
			go func() {
				if err := m.mgr.Connect(context.Background(), addr); err != nil {
					m.mgr.PostError(err)
				}
			}()
		}
	case "/peers":
		ids := m.mgr.PeerIDs()
		if len(ids) == 0 {
			m = m.sys("no peers connected")
		} else {
			m = m.sys(fmt.Sprintf("%d peer(s) connected:", len(ids)))
			for _, id := range ids {
				m = m.sys("  " + id)
			}
		}
	case "/address", "/addr":
		for _, addr := range m.addrs {
			m = m.sys(addr)
		}
	default:
		m = m.sys("unknown command: " + parts[0])
	}
	return m
}

func (m model) handleEvent(e chat.Event) model {
	switch e.Kind {
	case chat.KindMessage:
		m = m.appendMsg(chatMsg{e.PeerID, e.Content, time.Now()})
	case chat.KindPeerJoined:
		m = m.sys("*** " + shortID(e.PeerID) + " joined")
	case chat.KindPeerLeft:
		m = m.sys("*** " + shortID(e.PeerID) + " left")
	case chat.KindError:
		m = m.appendMsg(chatMsg{"err", e.Err.Error(), time.Now()})
	}
	return m
}

func (m model) appendMsg(msg chatMsg) model {
	m.messages = append(m.messages, msg)
	if m.ready {
		m.viewport.SetContent(m.renderMessages())
		m.viewport.GotoBottom()
	}
	return m
}

func (m model) sys(content string) model {
	return m.appendMsg(chatMsg{"sys", content, time.Now()})
}

func (m model) renderMessages() string {
	var sb strings.Builder
	for _, msg := range m.messages {
		ts := timeStyle.Render(msg.ts.Format("15:04"))
		switch msg.from {
		case "sys":
			sb.WriteString(fmt.Sprintf("%s  %s\n", ts, systemStyle.Render(msg.content)))
		case "err":
			sb.WriteString(fmt.Sprintf("%s  %s\n", ts, errorStyle.Render("error: "+msg.content)))
		case "you":
			sb.WriteString(fmt.Sprintf("%s  %s  %s\n", ts, youNameStyle.Render("you"), msg.content))
		default:
			sb.WriteString(fmt.Sprintf("%s  %s  %s\n", ts, peerNameStyle.Render(shortID(msg.from)), msg.content))
		}
	}
	return sb.String()
}

func (m model) View() string {
	if !m.ready {
		return "\n  loading…"
	}

	// Header bar
	left := " p2p-chat "
	right := fmt.Sprintf(" %d peer(s) ", m.mgr.PeerCount())
	gap := m.width - len(left) - len(right)
	if gap < 0 {
		gap = 0
	}
	header := headerStyle.Width(m.width).Render(left + strings.Repeat(" ", gap) + right)

	div := divStyle.Render(strings.Repeat("─", m.width))
	inputLine := promptStyle.Render("> ") + m.input.View()
	hints := hintStyle.Render("  /connect <addr>   /peers   /address   /help   ctrl+c quit")

	return strings.Join([]string{header, m.viewport.View(), div, inputLine, hints}, "\n")
}

func shortID(id string) string {
	if len(id) <= 12 {
		return id
	}
	return "…" + id[len(id)-8:]
}
