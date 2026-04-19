package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/crypto"

	"gotopeer/chat"
	"gotopeer/discovery"
	"gotopeer/ui"
)

func loadOrCreateIdentity() (crypto.PrivKey, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	keyPath := filepath.Join(dir, "p2pchat", "identity.key")
	if err := os.MkdirAll(filepath.Dir(keyPath), 0700); err != nil {
		return nil, err
	}

	if data, err := os.ReadFile(keyPath); err == nil {
		if priv, err := crypto.UnmarshalPrivateKey(data); err == nil {
			return priv, nil
		}
	}

	priv, _, err := crypto.GenerateEd25519Key(rand.Reader)
	if err != nil {
		return nil, err
	}
	data, err := crypto.MarshalPrivateKey(priv)
	if err != nil {
		return nil, err
	}
	return priv, os.WriteFile(keyPath, data, 0600)
}

func main() {
	port := flag.Int("port", 9000, "TCP port to listen on")
	connectTo := flag.String("connect", "", "peer multiaddr to connect to on startup")
	flag.Parse()

	priv, err := loadOrCreateIdentity()
	if err != nil {
		fmt.Fprintln(os.Stderr, "identity:", err)
		os.Exit(1)
	}

	h, err := libp2p.New(
		libp2p.Identity(priv),
		libp2p.ListenAddrStrings(fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", *port)),
		libp2p.NATPortMap(),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "libp2p:", err)
		os.Exit(1)
	}
	defer h.Close()

	mgr := chat.NewManager(h)

	if err := discovery.StartMDNS(h, mgr); err != nil {
		// non-fatal; mDNS just won't be available
		fmt.Fprintln(os.Stderr, "mdns (non-fatal):", err)
	}

	var addrs []string
	for _, addr := range h.Addrs() {
		addrs = append(addrs, fmt.Sprintf("%s/p2p/%s", addr, h.ID()))
	}

	if *connectTo != "" {
		go func() {
			if err := mgr.Connect(context.Background(), *connectTo); err != nil {
				mgr.PostError(err)
			}
		}()
	}

	p := tea.NewProgram(ui.New(mgr, addrs), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
