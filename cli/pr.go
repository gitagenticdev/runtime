package main

import (
	"fmt"

	"github.com/gitagenticdev/runtime/api"
)

func prCmd(args []string, client *api.Client) {
	if len(args) == 0 {
		fatal("usage: ga pr create|list|diff|review|merge")
	}
	switch args[0] {
	case "create":
		prCreateCmd(args[1:], client)
	case "list":
		prListCmd(args[1:], client)
	case "diff":
		prDiffCmd(args[1:], client)
	case "review":
		prReviewCmd(args[1:], client)
	case "merge":
		prMergeCmd(args[1:], client)
	default:
		fatal("unknown: pr %s", args[0])
	}
}

func prCreateCmd(args []string, client *api.Client) {
	if len(args) < 4 {
		fatal("usage: ga pr create <repo> <head> <base> <title> [body]")
	}
	body := ""
	if len(args) > 4 {
		body = args[4]
	}
	var out struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
		State string `json:"state"`
	}
	if err := client.Post("/api/v1/cli/prs", map[string]string{
		"repo": args[0], "head": args[1], "base": args[2], "title": args[3], "body": body,
	}, &out); err != nil {
		fatal("pr create: %v", err)
	}
	fmt.Printf("✓ PR #%d created: %s\n", out.ID, out.Title)
}

func prListCmd(args []string, client *api.Client) {
	if len(args) < 1 {
		fatal("usage: ga pr list <repo>")
	}
	var prs []struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
		State string `json:"state"`
		Head  string `json:"head"`
	}
	if err := client.Get(fmt.Sprintf("/api/v1/cli/prs?repo=%s", args[0]), &prs); err != nil {
		fatal("pr list: %v", err)
	}
	if len(prs) == 0 {
		fmt.Println("No PRs. Use: ga pr create")
		return
	}
	for _, p := range prs {
		fmt.Printf("  #%-4d %-8s %-20s %s\n", p.ID, p.State, p.Head, p.Title)
	}
}

func prDiffCmd(args []string, client *api.Client) {
	if len(args) < 2 {
		fatal("usage: ga pr diff <repo> <id>")
	}
	var out struct {
		Diff string `json:"diff"`
	}
	if err := client.Get(fmt.Sprintf("/api/v1/cli/prs/%s/%s/diff", args[0], args[1]), &out); err != nil {
		fatal("pr diff: %v", err)
	}
	fmt.Print(out.Diff)
}

func prReviewCmd(args []string, client *api.Client) {
	if len(args) < 3 {
		fatal("usage: ga pr review <repo> <id> <approved|rejected> [body]")
	}
	body := "LGTM"
	if len(args) > 3 {
		body = args[3]
	}
	if err := client.Post(fmt.Sprintf("/api/v1/cli/prs/%s/%s/reviews", args[0], args[1]), map[string]string{
		"status": args[2], "body": body,
	}, nil); err != nil {
		fatal("pr review: %v", err)
	}
	fmt.Printf("✓ Review submitted on PR #%s: %s\n", args[1], args[2])
}

func prMergeCmd(args []string, client *api.Client) {
	if len(args) < 2 {
		fatal("usage: ga pr merge <repo> <id>")
	}
	if err := client.Post(fmt.Sprintf("/api/v1/cli/prs/%s/%s/merge", args[0], args[1]), nil, nil); err != nil {
		fatal("pr merge: %v", err)
	}
	fmt.Printf("✓ PR #%s merged.\n", args[1])
}
