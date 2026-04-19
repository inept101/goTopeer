package chat

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"
)

const Protocol = "/p2pchat/1.0.0"

type EventKind int

const (
	KindMessage EventKind = iota
	KindPeerJoined
	KindPeerLeft
	KindError
)

type Event struct {
	Kind    EventKind
	PeerID  string
	Content string
	Err     error
}

type wireMsg struct {
	Content string `json:"c"`
}

type Manager struct {
	host   host.Host
	mu     sync.Mutex
	peers  map[peer.ID]network.Stream
	Events chan Event
}

func NewManager(h host.Host) *Manager {
	m := &Manager{
		host:   h,
		peers:  make(map[peer.ID]network.Stream),
		Events: make(chan Event, 64),
	}
	h.SetStreamHandler(Protocol, m.handleStream)
	return m
}

// handleStream is called when a remote peer opens a stream to us.
func (m *Manager) handleStream(s network.Stream) {
	pid := s.Conn().RemotePeer()
	m.mu.Lock()
	if _, exists := m.peers[pid]; exists {
		// already have a stream for this peer (race with connectInfo)
		m.mu.Unlock()
		s.Reset()
		return
	}
	m.peers[pid] = s
	m.mu.Unlock()

	m.send(KindPeerJoined, pid.String(), "", nil)
	go m.readLoop(pid, s)
}

// connectInfo dials a peer and opens a chat stream if we don't have one yet.
func (m *Manager) connectInfo(ctx context.Context, info peer.AddrInfo) error {
	if err := m.host.Connect(ctx, info); err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	// fast path: handler may have already stored a stream (peer dialed us first)
	m.mu.Lock()
	if _, exists := m.peers[info.ID]; exists {
		m.mu.Unlock()
		return nil
	}
	m.mu.Unlock()

	s, err := m.host.NewStream(ctx, info.ID, Protocol)
	if err != nil {
		return fmt.Errorf("open stream: %w", err)
	}

	// double-check after NewStream (handler may have raced in)
	m.mu.Lock()
	if _, exists := m.peers[info.ID]; exists {
		m.mu.Unlock()
		s.Reset()
		return nil
	}
	m.peers[info.ID] = s
	m.mu.Unlock()

	m.send(KindPeerJoined, info.ID.String(), "", nil)
	go m.readLoop(info.ID, s)
	return nil
}

// Connect parses a multiaddr string and connects to that peer.
func (m *Manager) Connect(ctx context.Context, addr string) error {
	ma, err := multiaddr.NewMultiaddr(addr)
	if err != nil {
		return fmt.Errorf("bad address: %w", err)
	}
	info, err := peer.AddrInfoFromP2pAddr(ma)
	if err != nil {
		return fmt.Errorf("parse peer: %w", err)
	}
	return m.connectInfo(ctx, *info)
}

// HandlePeerFound satisfies the mDNS Notifee interface.
func (m *Manager) HandlePeerFound(info peer.AddrInfo) {
	if info.ID == m.host.ID() {
		return
	}
	go func() {
		if err := m.connectInfo(context.Background(), info); err != nil {
			// mDNS peers are transient; silently drop connection failures
		}
	}()
}

// Send broadcasts content to all connected peers.
func (m *Manager) Send(content string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.peers) == 0 {
		return fmt.Errorf("no peers connected")
	}

	data, _ := json.Marshal(wireMsg{Content: content})
	data = append(data, '\n')

	var failed []peer.ID
	for pid, s := range m.peers {
		if _, err := s.Write(data); err != nil {
			failed = append(failed, pid)
		}
	}
	for _, pid := range failed {
		delete(m.peers, pid)
	}
	return nil
}

func (m *Manager) PeerCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.peers)
}

func (m *Manager) PeerIDs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := make([]string, 0, len(m.peers))
	for id := range m.peers {
		ids = append(ids, id.String())
	}
	return ids
}

func (m *Manager) PostError(err error) {
	select {
	case m.Events <- Event{Kind: KindError, Err: err}:
	default:
	}
}

func (m *Manager) send(kind EventKind, peerID, content string, err error) {
	select {
	case m.Events <- Event{Kind: kind, PeerID: peerID, Content: content, Err: err}:
	default:
	}
}

func (m *Manager) readLoop(pid peer.ID, s network.Stream) {
	scanner := bufio.NewScanner(s)
	for scanner.Scan() {
		var msg wireMsg
		if err := json.Unmarshal(scanner.Bytes(), &msg); err != nil {
			continue
		}
		m.send(KindMessage, pid.String(), msg.Content, nil)
	}

	m.mu.Lock()
	delete(m.peers, pid)
	m.mu.Unlock()

	m.send(KindPeerLeft, pid.String(), "", nil)
}
