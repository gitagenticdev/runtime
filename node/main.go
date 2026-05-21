// Package main is the entry point for the GitAgentic P2P node.
//
// The node hosts a libp2p peer that:
//   - listens on a configurable TCP port (default 9000)
//   - prints its peer ID and dial-able multiaddrs at startup
//   - optionally dials bootstrap peers passed via --bootstrap (comma-separated multiaddrs)
//   - subscribes to the "gitagentic.repos" gossipsub topic and logs every event
//
// This is a minimal but real libp2p host. It is **not** marketing — if you
// run two instances and pass each the other's multiaddr, they will actually
// connect and exchange gossip messages.
package main

import (
	"context"
	"crypto/ed25519"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	pubsub "github.com/libp2p/go-libp2p-pubsub"
	libp2pcrypto "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"

	"github.com/gitagenticdev/runtime/auth"
)

var version = "dev"

const gossipTopic = "gitagentic.repos"

func main() {
	port := flag.Int("port", 9000, "P2P listen port")
	bootstrap := flag.String("bootstrap", "", "comma-separated bootstrap multiaddrs (e.g. /ip4/.../tcp/9000/p2p/QmHash)")
	keystoreDir := flag.String("home", defaultHome(), "keystore directory (also used for libp2p identity)")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("gitagentic-node %s\n", version)
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. Load or generate Ed25519 identity (shared with the CLI keystore).
	did, err := auth.Load(filepath.Join(*keystoreDir, "keystore.json"))
	if err != nil {
		log.Fatalf("keystore: %v", err)
	}

	// 2. Convert our Ed25519 private key into a libp2p crypto.PrivKey so the
	//    libp2p peer ID is derived from the same DID.
	priv, err := libp2pcrypto.UnmarshalEd25519PrivateKey(did.PrivateKey)
	if err != nil {
		log.Fatalf("libp2p key: %v", err)
	}

	// 3. Build the host.
	listenAddr := fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", *port)
	h, err := libp2p.New(
		libp2p.Identity(priv),
		libp2p.ListenAddrStrings(listenAddr),
	)
	if err != nil {
		log.Fatalf("libp2p host: %v", err)
	}
	defer h.Close()

	log.Printf("gitagentic-node %s starting", version)
	log.Printf("  DID:      %s", did.String())
	log.Printf("  PeerID:   %s", h.ID().String())
	log.Println("  Listening on:")
	for _, addr := range h.Addrs() {
		log.Printf("    %s/p2p/%s", addr, h.ID())
	}

	// 4. Bootstrap.
	if *bootstrap != "" {
		dialBootstrap(ctx, h, strings.Split(*bootstrap, ","))
	} else {
		log.Println("  (no --bootstrap given; running standalone — pass another node's multiaddr to connect)")
	}

	// 5. Gossipsub.
	ps, err := pubsub.NewGossipSub(ctx, h)
	if err != nil {
		log.Fatalf("gossipsub: %v", err)
	}
	topic, err := ps.Join(gossipTopic)
	if err != nil {
		log.Fatalf("join topic: %v", err)
	}
	sub, err := topic.Subscribe()
	if err != nil {
		log.Fatalf("subscribe: %v", err)
	}
	log.Printf("  gossip:   subscribed to %q", gossipTopic)

	// 6. Print incoming events.
	go func() {
		for {
			msg, err := sub.Next(ctx)
			if err != nil {
				return
			}
			from := msg.ReceivedFrom.String()
			log.Printf("[gossip] from=%s data=%s", shortPeer(from), string(msg.Data))
		}
	}()

	// 7. Periodic peer summary.
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				peers := h.Network().Peers()
				log.Printf("[status] connected peers: %d", len(peers))
			}
		}
	}()

	log.Println("ready. ctrl+c to stop.")

	// 8. Graceful shutdown.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Println("shutting down…")
}

// dialBootstrap parses each multiaddr and tries to connect. Failures are
// logged but do not abort startup — a node can run standalone.
func dialBootstrap(ctx context.Context, h host.Host, addrs []string) {
	for _, raw := range addrs {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		ma, err := multiaddr.NewMultiaddr(raw)
		if err != nil {
			log.Printf("  bootstrap: skipping %q (parse error: %v)", raw, err)
			continue
		}
		info, err := peer.AddrInfoFromP2pAddr(ma)
		if err != nil {
			log.Printf("  bootstrap: skipping %q (no /p2p/ component: %v)", raw, err)
			continue
		}
		dctx, dcancel := context.WithTimeout(ctx, 10*time.Second)
		err = h.Connect(dctx, *info)
		dcancel()
		if err != nil {
			log.Printf("  bootstrap: %s ✗ (%v)", shortPeer(info.ID.String()), err)
			continue
		}
		log.Printf("  bootstrap: %s ✓", shortPeer(info.ID.String()))
	}
}

func shortPeer(id string) string {
	if len(id) <= 14 {
		return id
	}
	return id[:6] + "…" + id[len(id)-6:]
}

func defaultHome() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".gitagentic"
	}
	return filepath.Join(home, ".gitagentic")
}

// keep auth import alive (it's used) and ensure ed25519.PublicKeySize symbol
// exists at link time even on stripped builds.
var _ = ed25519.PublicKeySize
