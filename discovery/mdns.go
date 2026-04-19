package discovery

import (
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/discovery/mdns"
)

// PeerFoundHandler is implemented by chat.Manager; mirrors mdns.Notifee.
type PeerFoundHandler interface {
	HandlePeerFound(peer.AddrInfo)
}

type notifee struct{ h PeerFoundHandler }

func (n *notifee) HandlePeerFound(info peer.AddrInfo) { n.h.HandlePeerFound(info) }

// StartMDNS advertises on the LAN and calls handler when a peer is found.
func StartMDNS(h host.Host, handler PeerFoundHandler) error {
	svc := mdns.NewMdnsService(h, "p2pchat", &notifee{h: handler})
	return svc.Start()
}
