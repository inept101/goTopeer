# gotopeer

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

## Quick Start

**Prerequisites:** Go 1.22+

```bash
git clone https://github.com/inept101/goTopeer.git
cd goTopeer
```

### Run without building

```bash
go run . --port 9000
```

That's it — no build step needed. Go compiles and runs in one command.

### Or build a binary first

```bash
go build -o gotopeer .        # Linux / macOS
go build -o gotopeer.exe .    # Windows

./gotopeer --port 9000
```

---

## Connecting to Someone

### On the same machine (two terminals)

**Terminal 1** — start and note the address it prints:
```bash
go run . --port 9000
```
You'll see a line like:
```
listen: /ip4/127.0.0.1/tcp/9000/p2p/12D3KooWAbcd...
```

**Terminal 2** — paste that address after `--connect`:
```bash
go run . --port 9001 --connect /ip4/127.0.0.1/tcp/9000/p2p/12D3KooWAbcd...
```

Both terminals will show `*** joined` and you can start chatting.

> You can also get your address any time from inside the UI with `/address`.

---

### On the same Wi-Fi / LAN (zero config)

Just run on both machines — they find each other automatically:

```bash
# Machine A
go run .

# Machine B (same network)
go run .
# *** …kMno joined  ← appears on its own within a few seconds
```

No address sharing needed.

---

### Over the internet (different networks)

**Person A** — start and share their address:
```bash
go run . --port 9000
# then type /address inside the chat
# share the /ip4/<public-ip>/tcp/9000/p2p/12D3KooW... line
```

**Person B** — connect using that address:
```bash
go run . --connect /ip4/<public-ip>/tcp/9000/p2p/12D3KooW...
```

> **Behind a router?** libp2p tries UPnP port mapping automatically. If it doesn't work, the person with the more open network should be the one to share their address and wait for the other to connect.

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
gotopeer/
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
