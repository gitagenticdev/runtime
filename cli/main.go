// Package main implements the `ga` CLI tool.
//
// The CLI keeps an Ed25519 keypair in ~/.gitagentic/keystore.json and
// signs every API request to the GitAgentic backend. By default it
// targets https://gitagentic.dev (override with GITAGENTIC_API).
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/gitagenticdev/runtime/api"
	"github.com/gitagenticdev/runtime/auth"
)

var version = "dev"

const usage = `ga — GitAgentic CLI

Usage:
  ga <command> [flags]

Identity:
  did show               print this machine's DID
  did register [name]    register the DID with the network (idempotent)

Repos:
  init <name>            create a repo on the network
  push <name>            record a push for a repo
  repo list              list recent repos

Network:
  network stats          show network counters
  node list              list nodes

Agents:
  agent spawn [model]    spawn an agent with a fresh DID
  agent list             list recent agents

Pull Requests:
  pr create <repo> <head> <base> <title> [body]
  pr list <repo>
  pr diff <repo> <id>
  pr review <repo> <id> <approved|rejected> [body]
  pr merge <repo> <id>

Issues:
  issue create <repo> <title> <body> [labels]
  issue list <repo>
  issue close <repo> <id>

Misc:
  version                print version
  help                   this message

Env:
  GITAGENTIC_API   API base URL (default: https://gitagentic.dev)
  GITAGENTIC_HOME  keystore dir  (default: ~/.gitagentic)`

func main() {
	flag.Usage = func() { fmt.Println(usage) }
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		fmt.Println(usage)
		os.Exit(1)
	}

	cmd := args[0]
	rest := args[1:]

	// Local-only commands first
	switch cmd {
	case "version", "-v", "--version":
		fmt.Printf("ga %s\n", version)
		return
	case "help", "-h", "--help":
		fmt.Println(usage)
		return
	}

	// Load DID from keystore (creates one if missing)
	did, err := auth.Load(keystorePath())
	if err != nil {
		fatal("keystore: %v", err)
	}
	client := api.New(apiBase(), did)

	switch cmd {
	case "did":
		didCmd(rest, did, client)
	case "init":
		initCmd(rest, client)
	case "push":
		pushCmd(rest, client)
	case "repo":
		repoCmd(rest, client)
	case "network":
		networkCmd(rest, client)
	case "node":
		nodeCmd(rest, client)
	case "agent":
		agentCmd(rest, client)
	case "pr":
		prCmd(rest, client)
	case "issue":
		issueCmd(rest, client)
	default:
		fmt.Printf("unknown command: %s\n\n%s\n", cmd, usage)
		os.Exit(1)
	}
}

// ─── Commands ─────────────────────────────────────────────────────────────

func didCmd(args []string, did *auth.DID, c *api.Client) {
	sub := "show"
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "show":
		fmt.Printf("%s\n", did.String())
	case "register":
		name := "cli-user"
		if len(args) > 1 {
			name = args[1]
		}
		var out struct {
			DID        string `json:"did"`
			Registered string `json:"registered"`
		}
		if err := c.Post("/api/v1/cli/register", map[string]string{"name": name, "type": "developer"}, &out); err != nil {
			fatal("register: %v", err)
		}
		fmt.Printf("✓ registered %s\n  at %s\n", out.DID, out.Registered)
	default:
		fatal("unknown: did %s", sub)
	}
}

func initCmd(args []string, c *api.Client) {
	if len(args) == 0 {
		fatal("usage: ga init <name>")
	}
	name := args[0]
	var out struct {
		ID      int    `json:"id"`
		Name    string `json:"name"`
		DID     string `json:"did"`
		Owner   string `json:"owner"`
		Created string `json:"created"`
	}
	if err := c.Post("/api/v1/cli/repos", map[string]string{"name": name}, &out); err != nil {
		fatal("init: %v", err)
	}
	fmt.Printf("Initializing: %s\n  ✓ DID: %s\n  ✓ owner: %s\n  ✓ id: %d\nInitialized ./%s/\n",
		out.Name, out.DID, shortDID(out.Owner), out.ID, out.Name)
}

func pushCmd(args []string, c *api.Client) {
	if len(args) == 0 {
		fatal("usage: ga push <repo-name>")
	}
	body := map[string]any{"name": args[0], "objects": 1}
	var out struct {
		Repo    string `json:"repo"`
		CID     string `json:"cid"`
		Objects int    `json:"objects"`
		Pushed  string `json:"pushed"`
	}
	if err := c.Post("/api/v1/cli/push", body, &out); err != nil {
		fatal("push: %v", err)
	}
	fmt.Printf("Compressing objects: %d done.\nPinning to IPFS...\n  → node.gitagentic.dev ✓\n✓ pushed. CID: %s\n  at %s\n",
		out.Objects, out.CID, out.Pushed)
}

func repoCmd(args []string, c *api.Client) {
	if len(args) == 0 || args[0] != "list" {
		fatal("usage: ga repo list")
	}
	var repos []struct {
		Name    string `json:"name"`
		DID     string `json:"did"`
		CID     string `json:"cid"`
		Objects int    `json:"objects"`
		Created string `json:"created"`
	}
	if err := c.Get("/api/v1/cli/repos", &repos); err != nil {
		fatal("repo list: %v", err)
	}
	if len(repos) == 0 {
		fmt.Println("No repos yet. Use: ga init <name>")
		return
	}
	fmt.Printf("%-20s  %-40s  %5s  %s\n", "NAME", "DID", "OBJ", "CREATED")
	for _, r := range repos {
		fmt.Printf("%-20s  %-40s  %5d  %s\n", trunc(r.Name, 20), shortDID(r.DID), r.Objects, r.Created[:10])
	}
}

func networkCmd(args []string, c *api.Client) {
	if len(args) == 0 || args[0] != "stats" {
		fatal("usage: ga network stats")
	}
	var s struct {
		NodesOnline string `json:"nodesOnline"`
		Repos       int    `json:"repos"`
		Agents      int    `json:"agents"`
		Pushes      int    `json:"pushes"`
	}
	if err := c.Get("/api/v1/cli/network/stats", &s); err != nil {
		fatal("network stats: %v", err)
	}
	fmt.Printf("Nodes:  %s\nRepos:  %d\nAgents: %d\nPushes: %d\n", s.NodesOnline, s.Repos, s.Agents, s.Pushes)
}

func nodeCmd(args []string, c *api.Client) {
	if len(args) == 0 || args[0] != "list" {
		fatal("usage: ga node list")
	}
	var nodes []struct {
		Name   string `json:"name"`
		Region string `json:"region"`
		Flag   string `json:"flag"`
		Status string `json:"status"`
		Writes int    `json:"writes"`
	}
	if err := c.Get("/api/v1/cli/nodes", &nodes); err != nil {
		fatal("node list: %v", err)
	}
	fmt.Println("Nodes:")
	for _, n := range nodes {
		fmt.Printf("  ● %-25s %s %s  status:%s  writes:%d\n", n.Name, n.Flag, n.Region, n.Status, n.Writes)
	}
}

func agentCmd(args []string, c *api.Client) {
	if len(args) == 0 {
		fatal("usage: ga agent spawn|list")
	}
	switch args[0] {
	case "spawn":
		model := "claude-sonnet-4-6"
		if len(args) > 1 {
			model = args[1]
		}
		var out struct {
			DID     string `json:"did"`
			Model   string `json:"model"`
			Status  string `json:"status"`
			Spawned string `json:"spawned"`
		}
		if err := c.Post("/api/v1/cli/agents", map[string]string{"model": model}, &out); err != nil {
			fatal("agent spawn: %v", err)
		}
		fmt.Printf("Spawning %s...\n✓ Agent DID: %s\n  status: %s\n  spawned: %s\n", out.Model, out.DID, out.Status, out.Spawned)
	case "list":
		var agents []struct {
			DID     string `json:"did"`
			Model   string `json:"model"`
			Status  string `json:"status"`
			Spawned string `json:"spawned"`
		}
		if err := c.Get("/api/v1/cli/agents", &agents); err != nil {
			fatal("agent list: %v", err)
		}
		if len(agents) == 0 {
			fmt.Println("No agents yet. Use: ga agent spawn")
			return
		}
		for _, a := range agents {
			fmt.Printf("  ● %-30s  %-22s  %s\n", shortDID(a.DID), a.Model, a.Status)
		}
	default:
		fatal("unknown: agent %s", args[0])
	}
}

// ─── Helpers ──────────────────────────────────────────────────────────────

func apiBase() string {
	if v := os.Getenv("GITAGENTIC_API"); v != "" {
		return v
	}
	return "https://gitagentic.dev"
}

func keystorePath() string {
	if v := os.Getenv("GITAGENTIC_HOME"); v != "" {
		return v + "/keystore.json"
	}
	return auth.DefaultKeystorePath()
}

func shortDID(d string) string {
	if len(d) <= 28 {
		return d
	}
	return d[:18] + ".." + d[len(d)-6:]
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "ga: "+format+"\n", args...)
	os.Exit(1)
}

// keep import alive even if unused-by-flag in some build paths
var _ = strings.TrimSpace
