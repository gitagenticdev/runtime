// Package main implements the `ga` CLI tool.
package main

import (
	"flag"
	"fmt"
	"os"
)

var version = "dev"

const usage = `ga — GitAgentic CLI

Usage:
  ga <command> [args]

Commands:
  init <name>          create a new repo with a DID
  clone <name|did>     clone a repo by name or DID
  push [remote]        pin objects to IPFS, gossip CID
  pull [remote]        fetch latest from network
  did generate         generate an Ed25519 keypair
  did verify <did>     verify a DID against the network
  agent spawn          spawn an AI agent with its own DID
  agent list           list active agents
  pr create            open a pull request
  node list            list online nodes
  network stats        network-wide statistics
  log                  show recent push history
  version              print version
  help                 show this help`

func main() {
	flag.Usage = func() { fmt.Println(usage) }
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Println(usage)
		os.Exit(1)
	}

	switch flag.Arg(0) {
	case "version":
		fmt.Printf("ga %s\n", version)
	case "help", "-h", "--help":
		fmt.Println(usage)
	default:
		fmt.Printf("not implemented yet: %s\n", flag.Arg(0))
		fmt.Println("see https://github.com/gitagentic/runtime")
		os.Exit(1)
	}
}
