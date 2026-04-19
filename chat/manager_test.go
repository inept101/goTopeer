package chat_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"

	"gotopeer/chat"
)

// newHost creates a libp2p host on a random loopback port and registers cleanup.
func newHost(t *testing.T) host.Host {
	t.Helper()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	if err != nil {
		t.Fatalf("new host: %v", err)
	}
	t.Cleanup(func() { h.Close() })
	return h
}

// peerAddr returns a full multiaddr string including the /p2p/<peerID> suffix.
func peerAddr(h host.Host) string {
	return fmt.Sprintf("%s/p2p/%s", h.Addrs()[0], h.ID())
}

// nextEvent waits for the next event from the channel, failing the test on timeout.
func nextEvent(t *testing.T, ch <-chan chat.Event, timeout time.Duration) chat.Event {
	t.Helper()
	select {
	case e := <-ch:
		return e
	case <-time.After(timeout):
		t.Fatal("timed out waiting for event")
		return chat.Event{}
	}
}

// connectAndDrain connects mgrA to hB and drains the join events on both sides.
func connectAndDrain(t *testing.T, mgrA *chat.Manager, evA <-chan chat.Event, hB host.Host, evB <-chan chat.Event) {
	t.Helper()
	if err := mgrA.Connect(context.Background(), peerAddr(hB)); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	nextEvent(t, evA, 3*time.Second) // KindPeerJoined on A
	nextEvent(t, evB, 3*time.Second) // KindPeerJoined on B
}

// --- Tests ---

func TestConnect(t *testing.T) {
	hA, hB := newHost(t), newHost(t)
	mgrA := chat.NewManager(hA)
	mgrB := chat.NewManager(hB)

	if err := mgrA.Connect(context.Background(), peerAddr(hB)); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	evA := nextEvent(t, mgrA.Events, 3*time.Second)
	if evA.Kind != chat.KindPeerJoined {
		t.Errorf("mgrA: want KindPeerJoined, got %v", evA.Kind)
	}
	if evA.PeerID != hB.ID().String() {
		t.Errorf("mgrA peer ID: want %s, got %s", hB.ID(), evA.PeerID)
	}

	evB := nextEvent(t, mgrB.Events, 3*time.Second)
	if evB.Kind != chat.KindPeerJoined {
		t.Errorf("mgrB: want KindPeerJoined, got %v", evB.Kind)
	}
	if evB.PeerID != hA.ID().String() {
		t.Errorf("mgrB peer ID: want %s, got %s", hA.ID(), evB.PeerID)
	}
}

func TestSendReceive(t *testing.T) {
	hA, hB := newHost(t), newHost(t)
	mgrA := chat.NewManager(hA)
	mgrB := chat.NewManager(hB)
	connectAndDrain(t, mgrA, mgrA.Events, hB, mgrB.Events)

	const want = "hello from A"
	if err := mgrA.Send(want); err != nil {
		t.Fatalf("Send: %v", err)
	}

	ev := nextEvent(t, mgrB.Events, 3*time.Second)
	if ev.Kind != chat.KindMessage {
		t.Fatalf("want KindMessage, got %v", ev.Kind)
	}
	if ev.Content != want {
		t.Errorf("content: want %q, got %q", want, ev.Content)
	}
	if ev.PeerID != hA.ID().String() {
		t.Errorf("from peer: want %s, got %s", hA.ID(), ev.PeerID)
	}
}

func TestBidirectional(t *testing.T) {
	hA, hB := newHost(t), newHost(t)
	mgrA := chat.NewManager(hA)
	mgrB := chat.NewManager(hB)
	connectAndDrain(t, mgrA, mgrA.Events, hB, mgrB.Events)

	// A → B
	mgrA.Send("ping")
	if ev := nextEvent(t, mgrB.Events, 3*time.Second); ev.Content != "ping" {
		t.Errorf("B recv: want %q, got %q", "ping", ev.Content)
	}

	// B → A
	mgrB.Send("pong")
	if ev := nextEvent(t, mgrA.Events, 3*time.Second); ev.Content != "pong" {
		t.Errorf("A recv: want %q, got %q", "pong", ev.Content)
	}
}

func TestMultipleMessages(t *testing.T) {
	hA, hB := newHost(t), newHost(t)
	mgrA := chat.NewManager(hA)
	mgrB := chat.NewManager(hB)
	connectAndDrain(t, mgrA, mgrA.Events, hB, mgrB.Events)

	messages := []string{"one", "two", "three"}
	for _, m := range messages {
		if err := mgrA.Send(m); err != nil {
			t.Fatalf("Send(%q): %v", m, err)
		}
	}
	for _, want := range messages {
		ev := nextEvent(t, mgrB.Events, 3*time.Second)
		if ev.Content != want {
			t.Errorf("want %q, got %q", want, ev.Content)
		}
	}
}

func TestPeerCount(t *testing.T) {
	hA, hB := newHost(t), newHost(t)
	mgrA := chat.NewManager(hA)
	chat.NewManager(hB)

	if n := mgrA.PeerCount(); n != 0 {
		t.Errorf("before connect: want 0, got %d", n)
	}

	if err := mgrA.Connect(context.Background(), peerAddr(hB)); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	nextEvent(t, mgrA.Events, 3*time.Second)

	if n := mgrA.PeerCount(); n != 1 {
		t.Errorf("after connect: want 1, got %d", n)
	}
}

func TestPeerIDs(t *testing.T) {
	hA, hB := newHost(t), newHost(t)
	mgrA := chat.NewManager(hA)
	chat.NewManager(hB)

	if ids := mgrA.PeerIDs(); len(ids) != 0 {
		t.Errorf("before connect: want empty, got %v", ids)
	}

	if err := mgrA.Connect(context.Background(), peerAddr(hB)); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	nextEvent(t, mgrA.Events, 3*time.Second)

	ids := mgrA.PeerIDs()
	if len(ids) != 1 {
		t.Fatalf("after connect: want 1 ID, got %v", ids)
	}
	if ids[0] != hB.ID().String() {
		t.Errorf("peer ID: want %s, got %s", hB.ID(), ids[0])
	}
}

func TestSendWithNoPeers(t *testing.T) {
	h := newHost(t)
	mgr := chat.NewManager(h)
	if err := mgr.Send("hello"); err == nil {
		t.Error("expected error when sending with no peers connected")
	}
}

func TestConnectInvalidAddr(t *testing.T) {
	h := newHost(t)
	mgr := chat.NewManager(h)
	if err := mgr.Connect(context.Background(), "not-a-valid-addr"); err == nil {
		t.Error("expected error for invalid multiaddr")
	}
}

func TestDuplicateConnect(t *testing.T) {
	hA, hB := newHost(t), newHost(t)
	mgrA := chat.NewManager(hA)
	chat.NewManager(hB)

	addr := peerAddr(hB)
	if err := mgrA.Connect(context.Background(), addr); err != nil {
		t.Fatalf("first Connect: %v", err)
	}
	nextEvent(t, mgrA.Events, 3*time.Second)

	// Second connect should be a no-op — peer already tracked.
	if err := mgrA.Connect(context.Background(), addr); err != nil {
		t.Fatalf("second Connect: %v", err)
	}
	if n := mgrA.PeerCount(); n != 1 {
		t.Errorf("after duplicate connect: want 1 peer, got %d", n)
	}
	// No extra event should have been emitted.
	select {
	case ev := <-mgrA.Events:
		t.Errorf("unexpected event after duplicate connect: kind=%v", ev.Kind)
	default:
	}
}

func TestPeerDisconnect(t *testing.T) {
	hA := newHost(t)
	// hB is NOT registered with t.Cleanup; we close it manually below.
	hB, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	if err != nil {
		t.Fatalf("new host B: %v", err)
	}
	mgrA := chat.NewManager(hA)
	chat.NewManager(hB)

	if err := mgrA.Connect(context.Background(), peerAddr(hB)); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	nextEvent(t, mgrA.Events, 3*time.Second) // KindPeerJoined

	hB.Close() // abrupt disconnect

	ev := nextEvent(t, mgrA.Events, 5*time.Second)
	if ev.Kind != chat.KindPeerLeft {
		t.Errorf("want KindPeerLeft after disconnect, got %v", ev.Kind)
	}
	if mgrA.PeerCount() != 0 {
		t.Errorf("want 0 peers after disconnect, got %d", mgrA.PeerCount())
	}
}

func TestPostError(t *testing.T) {
	h := newHost(t)
	mgr := chat.NewManager(h)

	testErr := fmt.Errorf("something went wrong")
	mgr.PostError(testErr)

	ev := nextEvent(t, mgr.Events, time.Second)
	if ev.Kind != chat.KindError {
		t.Errorf("want KindError, got %v", ev.Kind)
	}
	if ev.Err != testErr {
		t.Errorf("want err %v, got %v", testErr, ev.Err)
	}
}
