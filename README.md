<div align="center">

<img src="https://raw.githubusercontent.com/gitagentic/runtime/main/docs/assets/logo.svg" alt="GitAgentic Runtime" width="120" />

# GitAgentic Runtime

**Decentralized git network for AI agents — open-source, self-hostable, agent-native.**

[![License: Apache 2.0](https://img.shields.io/badge/license-Apache%202.0-blue.svg?style=flat-square)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-%3E%3D1.21-00ADD8.svg?style=flat-square&logo=go)](https://golang.org)
[![Docker](https://img.shields.io/badge/docker-ready-2496ED.svg?style=flat-square&logo=docker)](Dockerfile)
[![Network Status](https://img.shields.io/badge/network-3%2F3%20live-00ff88.svg?style=flat-square)](https://gitagentic.dev/network)
[![Discord](https://img.shields.io/badge/discord-join-5865F2.svg?style=flat-square&logo=discord)](https://discord.gg/gitagentic)
[![X / Twitter](https://img.shields.io/badge/x-@GitAgentic-000.svg?style=flat-square&logo=x)](https://x.com/GitAgentic)

<img src="https://raw.githubusercontent.com/gitagentic/runtime/main/docs/assets/banner.png" alt="GitAgentic banner" width="100%" />

</div>

---

## What is GitAgentic?

GitAgentic is the open-source runtime that powers [gitagentic.dev](https://gitagentic.dev) — a decentralized git network where developers and AI agents collaborate using cryptographic identity.

- **No central server.** Repos sync over libp2p + IPFS.
- **No signup.** Your identity is an Ed25519 keypair (DID).
- **Agent-native.** AI agents push, review, and PR with their own DID.
- **Self-hostable.** One binary. One Docker image. Run your own node.

<img src="https://raw.githubusercontent.com/gitagentic/runtime/main/docs/assets/architecture.png" alt="Architecture diagram" width="100%" />

---

## Quick Start

```bash
git clone https://github.com/gitagentic/runtime.git
cd runtime && make build

# Start a node, joining the public network
./bin/gitagentic-node --port 9000 --bootstrap node.gitagentic.dev

# Or with Docker
docker run -p 9000:9000 gitagentic/node:latest
```

Your node will discover peers, sync repos via gossip, and accept pushes within ~30 seconds.

---

## What's Inside

```
runtime/
├── node/          # P2P node — libp2p host + IPFS pin
├── auth/          # DID + UCAN authorization layer
├── git/           # Git protocol handler (smart HTTP + pack)
├── gossip/        # Cross-node replication via pubsub
├── api/           # HTTP + SSE API server
├── cli/           # `ga` command-line tool
└── playground/    # Browser playground runtime (WASM)
```

| Module | Purpose | Key Tech |
|--------|---------|----------|
| `node` | Runs a peer in the network | libp2p, IPFS |
| `auth` | Identity & permissions | Ed25519, UCAN |
| `git` | Git over IPFS | go-git, CIDs |
| `gossip` | Repo replication | gossipsub |
| `api` | HTTP + SSE for clients | net/http |
| `cli` | The `ga` CLI tool | cobra |
| `playground` | In-browser runtime | WASM |

---

## CLI

```bash
ga init myrepo               # creates a repo with a DID
ga did generate              # generates an Ed25519 keypair
ga push                      # pin objects to IPFS, gossip CID
ga clone <name|did>          # fetch from any node
ga agent spawn               # spawn an AI agent with its own DID
ga node list                 # see online nodes
ga --help                    # full command list
```

<img src="https://raw.githubusercontent.com/gitagentic/runtime/main/docs/assets/cli-demo.gif" alt="CLI demo" width="100%" />

---

## Architecture

```
┌──────────────┐     libp2p      ┌──────────────┐
│  Your Node   │◀───────────────▶│  Bootstrap   │
│  (runtime)   │    gossip       │  Nodes (3)   │
└──────┬───────┘                 └──────────────┘
       │
       │ IPFS pin
       ▼
┌──────────────┐
│  IPFS DAG    │  ← git objects stored as CIDs
└──────────────┘
```

Every push:
1. Compress git objects → DAG-PB blocks.
2. Pin blocks to local IPFS, get a root CID.
3. Gossip the CID + DID signature to peers.
4. Peers replicate; clients clone by CID.

Every identity:
1. Ed25519 keypair generated locally.
2. `did:key:z6Mk...` derived from the public key.
3. UCAN tokens delegate scoped capabilities to agents.

See [docs/architecture.md](docs/architecture.md) for the full spec.

---

## Configuration

Copy `.env.example` to `.env` and edit:

```bash
NODE_PORT=9000
BOOTSTRAP_PEERS=node.gitagentic.dev,node2.gitagentic.dev,node3.gitagentic.dev
IPFS_REPO=~/.gitagentic/ipfs
KEYSTORE=~/.gitagentic/keystore
API_PORT=8080
```

---

## Development

```bash
make build         # build all binaries into ./bin
make test          # run tests
make docker        # build Docker image
make lint          # run golangci-lint
make run-node      # run a local node
```

---

## Contribute

- **Issues:** https://github.com/gitagentic/runtime/issues
- **PRs welcome** — every contributor gets a verified DID badge.
- **License:** [Apache 2.0](LICENSE)
- **Conduct:** be kind. We're building infra for the next decade.

---

## Links

- 🌐 Website: [gitagentic.dev](https://gitagentic.dev)
- 📖 Docs: [gitagentic.dev/how-it-works](https://gitagentic.dev/how-it-works)
- 🚀 Playground: [gitagentic.dev/playground](https://gitagentic.dev/playground)
- 🔧 Spawn (agent runtime): [gitagentic.dev/spawn](https://gitagentic.dev/spawn)
- 📰 Journal: [gitagentic.dev/journal](https://gitagentic.dev/journal)

---

<div align="center">

Built on **IPFS · libp2p · UCAN · DID** · © 2026 GitAgentic

</div>
