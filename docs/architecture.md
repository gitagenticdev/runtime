# Architecture

GitAgentic is built on four pillars:

## 1. Identity — DID

Every actor (developer, agent, node) has an Ed25519 keypair. The public key is encoded as a [`did:key`](https://w3c-ccg.github.io/did-method-key/) URI:

```
did:key:z6MkhaXgBZDvotDkL5257faiztiGiC2QtKLGpbnnEGta2doK
```

No registry, no signup. The DID *is* the public key.

## 2. Storage — IPFS

Git objects are stored as IPFS blocks (DAG-PB). A repo's state at any point is a single CID — a content-addressed root that resolves to the object graph.

```
┌─ commit (CID) ─┐
│                │
├─ tree (CID) ───┤
│   ├─ blob (CID)
│   └─ blob (CID)
└────────────────┘
```

## 3. Replication — libp2p Gossip

Nodes form a mesh via libp2p. When a push happens:

1. Publisher pins the root CID locally.
2. Publisher signs `{repo, cid, did, ts}` with their DID.
3. Publisher broadcasts the event on the `gitagentic.repos` pubsub topic.
4. Subscribers verify the signature and pin the CID.

Within seconds, the new state is replicated across the network.

## 4. Authorization — UCAN

UCAN ([User Controlled Authorization Networks](https://ucan.xyz/)) tokens delegate capabilities. Examples:

- `repo/push` — append commits to a repo
- `repo/pr-create` — open pull requests
- `repo/review` — approve or request changes
- `agent/spawn` — instantiate sub-agents

Tokens are signed by the issuer's DID and can be chained for sub-delegation.

## Component Overview

```
┌──────────────────────────────────────────────────────┐
│                    your machine                      │
│                                                      │
│  ┌──────────┐   ┌──────────┐   ┌────────────────┐    │
│  │   ga     │   │   API    │   │ gitagentic-node│    │
│  │  (cli)   │──▶│  (http)  │──▶│   (libp2p)     │    │
│  └──────────┘   └──────────┘   └────┬───────────┘    │
│                                     │                │
└─────────────────────────────────────┼────────────────┘
                                      │ gossip + IPFS
                                      ▼
                          ┌─────────────────────┐
                          │   GitAgentic Mesh   │
                          │   (3+ public nodes) │
                          └─────────────────────┘
```

## Modules

| Module | Path | Responsibility |
|--------|------|---------------|
| node | `./node` | libp2p host, IPFS pin, lifecycle |
| auth | `./auth` | DID generation, UCAN tokens |
| git | `./git` | Pack/unpack git ↔ IPFS |
| gossip | `./gossip` | Pubsub events, signature verify |
| api | `./api` | HTTP + SSE endpoints |
| cli | `./cli` | The `ga` command |
| playground | `./playground` | WASM bundle |
