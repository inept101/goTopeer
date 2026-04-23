package chat_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"gotopeer/chat"
)

// TestE2EMessaging is a focused end-to-end test that verifies both peers
// can send and receive messages across a real in-process libp2p connection.
func TestE2EMessaging(t *testing.T) {
	// --- setup ---
	hA, hB := newHost(t), newHost(t)
	mgrA := chat.NewManager(hA)
	mgrB := chat.NewManager(hB)

	addrB := peerAddr(hB)
	t.Logf("Peer A  id: %s", hA.ID())
	t.Logf("Peer B  id: %s", hB.ID())
	t.Logf("Peer B addr: %s", addrB)

	// --- connect A → B ---
	t.Log("\n[step 1] A connecting to B...")
	if err := mgrA.Connect(context.Background(), addrB); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	evA := nextEvent(t, mgrA.Events, 3*time.Second)
	evB := nextEvent(t, mgrB.Events, 3*time.Second)

	assertEvent(t, "A", evA, chat.KindPeerJoined, hB.ID().String(), "")
	assertEvent(t, "B", evB, chat.KindPeerJoined, hA.ID().String(), "")
	t.Logf("  ✓ A sees B joined")
	t.Logf("  ✓ B sees A joined")

	// --- A sends to B ---
	t.Log("\n[step 2] A → B: \"hello from A\"")
	if err := mgrA.Send("hello from A"); err != nil {
		t.Fatalf("A.Send: %v", err)
	}

	ev := nextEvent(t, mgrB.Events, 3*time.Second)
	assertEvent(t, "B recv", ev, chat.KindMessage, hA.ID().String(), "hello from A")
	t.Logf("  ✓ B received %q from A", ev.Content)

	// --- B sends to A ---
	t.Log("\n[step 3] B → A: \"hello from B\"")
	if err := mgrB.Send("hello from B"); err != nil {
		t.Fatalf("B.Send: %v", err)
	}

	ev = nextEvent(t, mgrA.Events, 3*time.Second)
	assertEvent(t, "A recv", ev, chat.KindMessage, hB.ID().String(), "hello from B")
	t.Logf("  ✓ A received %q from B", ev.Content)

	// --- multiple rapid messages ---
	t.Log("\n[step 4] rapid fire: A sends 5 messages to B")
	for i := 1; i <= 5; i++ {
		msg := fmt.Sprintf("msg-%d", i)
		if err := mgrA.Send(msg); err != nil {
			t.Fatalf("A.Send(%q): %v", msg, err)
		}
	}
	for i := 1; i <= 5; i++ {
		want := fmt.Sprintf("msg-%d", i)
		ev := nextEvent(t, mgrB.Events, 3*time.Second)
		if ev.Content != want {
			t.Errorf("  message %d: want %q, got %q", i, want, ev.Content)
		} else {
			t.Logf("  ✓ B received %q", ev.Content)
		}
	}

	// --- peer counts ---
	t.Log("\n[step 5] checking peer counts")
	if n := mgrA.PeerCount(); n != 1 {
		t.Errorf("  A.PeerCount: want 1, got %d", n)
	} else {
		t.Logf("  ✓ A sees 1 peer")
	}
	if n := mgrB.PeerCount(); n != 1 {
		t.Errorf("  B.PeerCount: want 1, got %d", n)
	} else {
		t.Logf("  ✓ B sees 1 peer")
	}

	t.Log("\nAll checks passed — both endpoints send and receive correctly.")
}

func assertEvent(t *testing.T, label string, ev chat.Event, wantKind chat.EventKind, wantPeerID, wantContent string) {
	t.Helper()
	if ev.Kind != wantKind {
		t.Errorf("%s: event kind: want %v, got %v", label, wantKind, ev.Kind)
	}
	if wantPeerID != "" && ev.PeerID != wantPeerID {
		t.Errorf("%s: peer ID: want %s, got %s", label, wantPeerID, ev.PeerID)
	}
	if wantContent != "" && ev.Content != wantContent {
		t.Errorf("%s: content: want %q, got %q", label, wantContent, ev.Content)
	}
}
