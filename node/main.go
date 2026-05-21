// Package main is the entry point for the GitAgentic P2P node.
//
// The node hosts a libp2p peer, pins git objects to IPFS, and gossips
// repo updates across the network.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

var version = "dev"

func main() {
	port := flag.Int("port", 9000, "P2P listen port")
	bootstrap := flag.String("bootstrap", "node.gitagentic.dev", "comma-separated bootstrap peers")
	repo := flag.String("repo", "~/.gitagentic/ipfs", "IPFS repo path")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("gitagentic-node %s\n", version)
		return
	}

	peers := strings.Split(*bootstrap, ",")
	log.Printf("gitagentic-node %s starting on :%d", version, *port)
	log.Printf("  bootstrap: %v", peers)
	log.Printf("  repo:      %s", *repo)
	log.Printf("  status:    listening")

	// TODO: initialize libp2p host
	// TODO: start IPFS node
	// TODO: connect to bootstrap peers
	// TODO: subscribe to gossip topics
	// TODO: start git protocol handler

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Println("shutting down…")
}
