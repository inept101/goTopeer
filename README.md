# p2p-chat

A serverless, encrypted, anonymous peer-to-peer terminal chat built with [libp2p](https://libp2p.io/) and [Bubble Tea](https://github.com/charmbracelet/bubbletea).

No accounts. No central server. No data stored anywhere. Peers connect directly.

---

## Demo

```
┌─ p2p-chat ──────────────────────────────────── 1 peer(s) ─┐
│                                                            │
│  14:32  p2p-chat ready — share your address to connect    │
│  14:32  listen: /ip4/192.168.1.5/tcp/9000/p2p/12D3Koo…   │
│  14:32  LAN peers discovered automatically via mDNS        │
│  14:33  *** …kMno joined                                  │
│  14:33  you   hey, you there?                             │
│  14:33  …kMno  yeah I'm here!                             │
│  14:34  you   sweet, it works                             │
│                                                            │
├────────────────────────────────────────────────────────────┤
│ > _                                                        │
│   /connect <addr>   /peers   /address   /help   ctrl+c    │
└────────────────────────────────────────────────────────────┘
```

---

## Features

- **No server** — peers connect directly using libp2p with NAT traversal
- **Encrypted** — all traffic uses the [Noise protocol](https://noiseprotocol.org/) (same as WireGuard)
- **Pseudonymous** — your identity is a cryptographic key, not a name or email
- **Persistent identity** — your PeerID stays the same across restarts
- **LAN autodiscovery** — peers on the same network find each other automatically via mDNS
- **Internet-ready** — connect across networks by sharing your multiaddr
- **Extensible** — built for file transfer support in a future phase

---

## Installation

**Prerequisites:** Go 1.22+

```bash
git clone <this-repo>
cd p2pchat
go build -o p2pchat .        # Linux / macOS
go build -o p2pchat.exe .    # Windows
```

---

## Usage

### Same machine (two terminals)

```bash
# Terminal 1
./p2pchat --port 9000

# Terminal 2 — copy the address shown in terminal 1
./p2pchat --port 9001 --connect /ip4/127.0.0.1/tcp/9000/p2p/12D3KooW...
```

### Same LAN (zero config)

Just run `./p2pchat` on both machines — mDNS auto-discovery connects them automatically within a few seconds.

```bash
# Machine A
./p2pchat

# Machine B (same Wi-Fi / LAN)
./p2pchat
# *** …kMno joined  ← appears automatically
```

### Different networks (internet)

Share your full multiaddr out-of-band (Signal, email, etc.).

```bash
# Step 1: start the listener and get your address
./p2pchat
# Use /address inside the chat to see your public multiaddr

# Step 2: the other person connects
./p2pchat --connect /ip4/203.0.113.5/tcp/9000/p2p/12D3KooWBcn...
```

> **Note on NAT:** If you're behind a home router, libp2p will attempt UPnP port mapping automatically (`NATPortMap`). If that fails, only peers who dial *you* will succeed — have the peer with the more accessible network listen.

---

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--port` | `9000` | TCP port to listen on |
| `--connect` | *(none)* | Peer multiaddr to connect to on startup |

---

## In-chat Commands

| Command | Description |
|---------|-------------|
| `/connect <multiaddr>` | Connect to a peer by their full address |
| `/peers` | List all currently connected peers |
| `/address` | Show your own listen addresses |
| `/help` | Print command reference |
| `Ctrl+C` or `/quit` | Exit |

Any input that doesn't start with `/` is sent as a chat message to all connected peers.

---

## How It Works

### No server, really?

libp2p handles everything a server would normally do:

- **Transport:** direct TCP connections between peers
- **Security:** Noise protocol handshake — messages are end-to-end encrypted
- **NAT traversal:** UPnP/PMP port mapping so peers behind routers can accept incoming connections
- **Discovery:** mDNS multicast on the local network (like how printers advertise themselves)
- **Multiplexing:** yamux stream multiplexer — multiple logical streams over one connection

The only "out-of-band" step for internet connections is exchanging your multiaddr (e.g. by pasting it in another app). No signalling server is involved.

### Identity

On first run, p2p-chat generates an **Ed25519 keypair** and saves it to:

| OS | Path |
|----|------|
| Windows | `%APPDATA%\p2pchat\identity.key` |
| macOS | `~/Library/Application Support/p2pchat/identity.key` |
| Linux | `~/.config/p2pchat/identity.key` |

Your **PeerID** is derived from the public key. It stays the same across restarts. Deleting the key file generates a new identity.

### Wire protocol

Messages are newline-delimited JSON sent over a libp2p stream with protocol ID `/p2pchat/1.0.0`:

```json
{"c":"hello world"}
```

The sender is identified by the stream's underlying connection (no spoofing possible).

---

## Architecture

```
p2pchat/
├── main.go            — flags, identity loading, libp2p host, program entry
├── chat/
│   └── manager.go     — stream lifecycle, send/receive, peer tracking
├── discovery/
│   └── mdns.go        — mDNS peer discovery (LAN)
└── ui/
    ├── model.go        — Bubble Tea model: all UI state and logic
    └── styles.go       — Lip Gloss colour definitions
```

**Data flow:**

```
libp2p stream
     │
     ▼
chat.Manager.readLoop()          (goroutine per peer)
     │ chat.Event
     ▼
Manager.Events  (buffered chan)
     │
     ▼
ui.waitForEvent()                (Bubble Tea Cmd)
     │ chatEventMsg
     ▼
model.Update() → model.handleEvent()
     │
     ▼
viewport.SetContent() → re-render
```

---

## Running Tests

```bash
go test ./...
```

Tests spin up real in-process libp2p hosts on loopback ports — no mocks, no stubs. This covers:

- Connect / disconnect detection
- Bidirectional message delivery
- Duplicate connection deduplication
- Error cases (invalid address, no peers)
- All UI commands and event handlers
- Message rendering

---

## Roadmap

- [x] Phase 1 — encrypted P2P chat (this release)
- [ ] Phase 2 — file transfer (`/send <file>` over `/p2pchat-ft/1.0.0` protocol)
- [ ] Phase 3 — multi-peer group chat
- [ ] Phase 4 — optional Tor transport for IP anonymity

---

## Privacy

Your IP address is visible to peers you connect to directly. p2p-chat provides **pseudonymity** (no name/account), not **anonymity** (hidden IP). For IP-level anonymity, route traffic through Tor (planned for Phase 4).
