package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p"
	"gotopeer/chat"
)

func newTestManager(t *testing.T) *chat.Manager {
	t.Helper()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	if err != nil {
		t.Fatalf("new host: %v", err)
	}
	t.Cleanup(func() { h.Close() })
	return chat.NewManager(h)
}

// --- shortID ---

func TestShortIDShort(t *testing.T) {
	cases := []string{"", "a", "hello", "123456789012"}
	for _, id := range cases {
		if got := shortID(id); got != id {
			t.Errorf("shortID(%q): want unchanged %q, got %q", id, id, got)
		}
	}
}

func TestShortIDLong(t *testing.T) {
	// 13 chars: id[13-8:] = id[5:] = "67890123"
	if got := shortID("1234567890123"); got != "…67890123" {
		t.Errorf("got %q, want %q", got, "…67890123")
	}

	// 20 chars: id[20-8:] = id[12:] = "789012345678" — wait, 8 chars from pos 12
	// "12345678901234567890"[12:] = "34567890" (chars 12..19)
	if got := shortID("12345678901234567890"); got != "…34567890" {
		t.Errorf("got %q, want %q", got, "…34567890")
	}
}

func TestShortIDExactly12(t *testing.T) {
	id := "123456789012" // exactly 12 chars — must be returned unchanged
	if got := shortID(id); got != id {
		t.Errorf("shortID(%q) = %q, want unchanged", id, got)
	}
}

// --- model initialisation ---

func TestNewModelHasStartupMessages(t *testing.T) {
	mgr := newTestManager(t)
	addrs := []string{"/ip4/127.0.0.1/tcp/9000/p2p/QmTest"}
	m := New(mgr, addrs)

	if len(m.messages) == 0 {
		t.Fatal("expected startup messages, got none")
	}

	// Verify the listen address appears in the startup messages.
	found := false
	for _, msg := range m.messages {
		if strings.Contains(msg.content, addrs[0]) {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("startup messages don't contain the listen address %s", addrs[0])
	}
}

func TestNewModelAllSystemMessages(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	for _, msg := range m.messages {
		if msg.from != "sys" {
			t.Errorf("startup message from %q, want %q", msg.from, "sys")
		}
	}
}

func TestNewModelNotReady(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	if m.ready {
		t.Error("model should not be ready before receiving WindowSizeMsg")
	}
}

// --- handleEvent ---

func TestHandleEventMessage(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	before := len(m.messages)

	m = m.handleEvent(chat.Event{
		Kind:    chat.KindMessage,
		PeerID:  "12D3KooWTestPeer",
		Content: "hello world",
	})

	if len(m.messages) != before+1 {
		t.Fatalf("want %d messages, got %d", before+1, len(m.messages))
	}
	last := m.messages[len(m.messages)-1]
	if last.content != "hello world" {
		t.Errorf("content: want %q, got %q", "hello world", last.content)
	}
	if last.from != "12D3KooWTestPeer" {
		t.Errorf("from: want %q, got %q", "12D3KooWTestPeer", last.from)
	}
}

func TestHandleEventPeerJoined(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	before := len(m.messages)

	m = m.handleEvent(chat.Event{Kind: chat.KindPeerJoined, PeerID: "somepeer"})

	if len(m.messages) != before+1 {
		t.Fatalf("want %d messages, got %d", before+1, len(m.messages))
	}
	last := m.messages[len(m.messages)-1]
	if !strings.Contains(last.content, "joined") {
		t.Errorf("expected 'joined' in system message, got %q", last.content)
	}
	if last.from != "sys" {
		t.Errorf("from: want %q, got %q", "sys", last.from)
	}
}

func TestHandleEventPeerLeft(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	before := len(m.messages)

	m = m.handleEvent(chat.Event{Kind: chat.KindPeerLeft, PeerID: "somepeer"})

	if len(m.messages) != before+1 {
		t.Fatalf("want %d messages, got %d", before+1, len(m.messages))
	}
	last := m.messages[len(m.messages)-1]
	if !strings.Contains(last.content, "left") {
		t.Errorf("expected 'left' in system message, got %q", last.content)
	}
}

func TestHandleEventError(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	before := len(m.messages)

	m = m.handleEvent(chat.Event{
		Kind: chat.KindError,
		Err:  fmt.Errorf("connection refused"),
	})

	if len(m.messages) != before+1 {
		t.Fatalf("want %d messages, got %d", before+1, len(m.messages))
	}
	last := m.messages[len(m.messages)-1]
	if last.from != "err" {
		t.Errorf("from: want %q, got %q", "err", last.from)
	}
}

// --- handleCommand ---

func TestHandleCommandHelp(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	before := len(m.messages)

	m = m.handleCommand("/help")

	if len(m.messages) <= before {
		t.Error("expected /help to add at least one message")
	}
	combined := collectContent(m.messages[before:])
	for _, keyword := range []string{"/connect", "/peers", "/address"} {
		if !strings.Contains(combined, keyword) {
			t.Errorf("/help output missing %q", keyword)
		}
	}
}

func TestHandleCommandPeersEmpty(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	before := len(m.messages)

	m = m.handleCommand("/peers")

	combined := collectContent(m.messages[before:])
	if !strings.Contains(combined, "no peers") {
		t.Errorf("expected 'no peers' message, got %q", combined)
	}
}

func TestHandleCommandAddress(t *testing.T) {
	mgr := newTestManager(t)
	testAddr := "/ip4/1.2.3.4/tcp/9000/p2p/QmTest"
	m := New(mgr, []string{testAddr})
	before := len(m.messages)

	m = m.handleCommand("/address")

	combined := collectContent(m.messages[before:])
	if !strings.Contains(combined, testAddr) {
		t.Errorf("expected address %q in output, got %q", testAddr, combined)
	}
}

func TestHandleCommandAddrAlias(t *testing.T) {
	mgr := newTestManager(t)
	testAddr := "/ip4/1.2.3.4/tcp/9000/p2p/QmTest"
	m := New(mgr, []string{testAddr})
	before := len(m.messages)

	m = m.handleCommand("/addr")

	combined := collectContent(m.messages[before:])
	if !strings.Contains(combined, testAddr) {
		t.Errorf("/addr: expected address in output, got %q", combined)
	}
}

func TestHandleCommandConnectMissingArg(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	before := len(m.messages)

	m = m.handleCommand("/connect")

	combined := collectContent(m.messages[before:])
	if !strings.Contains(combined, "usage") {
		t.Errorf("expected usage hint, got %q", combined)
	}
}

func TestHandleCommandUnknown(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	before := len(m.messages)

	m = m.handleCommand("/notacommand")

	combined := collectContent(m.messages[before:])
	if !strings.Contains(combined, "unknown") {
		t.Errorf("expected 'unknown' in output, got %q", combined)
	}
}

// --- renderMessages ---

func TestRenderMessagesYou(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	m.messages = []chatMsg{{from: "you", content: "hi there", ts: time.Now()}}

	rendered := m.renderMessages()
	if !strings.Contains(rendered, "you") {
		t.Errorf("expected 'you' label in rendered output:\n%s", rendered)
	}
	if !strings.Contains(rendered, "hi there") {
		t.Errorf("expected message content in rendered output:\n%s", rendered)
	}
}

func TestRenderMessagesPeer(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	m.messages = []chatMsg{{from: "12D3KooWPeerXYZ", content: "hello", ts: time.Now()}}

	rendered := m.renderMessages()
	if !strings.Contains(rendered, "hello") {
		t.Errorf("expected message content in rendered output:\n%s", rendered)
	}
}

func TestRenderMessagesSystem(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	m.messages = []chatMsg{{from: "sys", content: "peer joined", ts: time.Now()}}

	rendered := m.renderMessages()
	if !strings.Contains(rendered, "peer joined") {
		t.Errorf("expected system message in rendered output:\n%s", rendered)
	}
}

func TestRenderMessagesError(t *testing.T) {
	mgr := newTestManager(t)
	m := New(mgr, nil)
	m.messages = []chatMsg{{from: "err", content: "connection refused", ts: time.Now()}}

	rendered := m.renderMessages()
	if !strings.Contains(rendered, "error") {
		t.Errorf("expected 'error' prefix in rendered output:\n%s", rendered)
	}
	if !strings.Contains(rendered, "connection refused") {
		t.Errorf("expected error text in rendered output:\n%s", rendered)
	}
}

// --- helpers ---

func collectContent(msgs []chatMsg) string {
	var parts []string
	for _, m := range msgs {
		parts = append(parts, m.content)
	}
	return strings.Join(parts, " ")
}
