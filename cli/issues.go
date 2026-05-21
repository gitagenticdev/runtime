package main

import (
	"fmt"
	"strings"

	"github.com/gitagenticdev/runtime/api"
)

func issueCmd(args []string, client *api.Client) {
	if len(args) == 0 {
		fatal("usage: ga issue create|list|close")
	}
	switch args[0] {
	case "create":
		issueCreateCmd(args[1:], client)
	case "list":
		issueListCmd(args[1:], client)
	case "close":
		issueCloseCmd(args[1:], client)
	default:
		fatal("unknown: issue %s", args[0])
	}
}

func issueCreateCmd(args []string, client *api.Client) {
	if len(args) < 3 {
		fatal("usage: ga issue create <repo> <title> <body> [labels]")
	}
	labels := ""
	if len(args) > 3 {
		labels = args[3]
	}
	var out struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
	}
	if err := client.Post("/api/v1/cli/issues", map[string]string{
		"repo": args[0], "title": args[1], "body": args[2], "labels": labels,
	}, &out); err != nil {
		fatal("issue create: %v", err)
	}
	fmt.Printf("✓ Issue #%d created: %s\n", out.ID, out.Title)
}

func issueListCmd(args []string, client *api.Client) {
	if len(args) < 1 {
		fatal("usage: ga issue list <repo>")
	}
	var issues []struct {
		ID     int      `json:"id"`
		Title  string   `json:"title"`
		Status string   `json:"status"`
		Labels []string `json:"labels"`
	}
	if err := client.Get(fmt.Sprintf("/api/v1/cli/issues?repo=%s", args[0]), &issues); err != nil {
		fatal("issue list: %v", err)
	}
	if len(issues) == 0 {
		fmt.Println("No issues. Use: ga issue create")
		return
	}
	for _, i := range issues {
		fmt.Printf("  #%-4d %-6s %-30s %s\n", i.ID, i.Status, i.Title, strings.Join(i.Labels, ","))
	}
}

func issueCloseCmd(args []string, client *api.Client) {
	if len(args) < 2 {
		fatal("usage: ga issue close <repo> <id>")
	}
	if err := client.Post(fmt.Sprintf("/api/v1/cli/issues/%s/%s/close", args[0], args[1]), nil, nil); err != nil {
		fatal("issue close: %v", err)
	}
	fmt.Printf("✓ Issue #%s closed.\n", args[1])
}
