// Package git contains the git-remote-gitagentic transport helper.
//
// Install as: go build -o git-remote-gitagentic ./git/transport.go
// Git calls this binary for URLs like: gitagentic://did:key:z6Mk.../repo-name
//
// This file is a standalone main when built with the "transport" build tag.

package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/gitagenticdev/runtime/auth"
)

const defaultNode = "http://localhost:8080"

func main() {
	if len(os.Args) < 3 {
		fatal("usage: git-remote-gitagentic <remote> <url>")
	}
	url := os.Args[2] // gitagentic://did:key:z6Mk.../repo-name
	owner, repo := parseURL(url)

	identity, err := auth.Load("")
	if err != nil {
		fatal("load identity: %v", err)
	}

	node := os.Getenv("GITAGENTIC_NODE")
	if node == "" {
		node = defaultNode
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		switch {
		case line == "capabilities":
			fmt.Println("push")
			fmt.Println("fetch")
			fmt.Println()
		case line == "list" || line == "list for-push":
			// List refs from remote — minimal: just report HEAD
			fmt.Println()
		case strings.HasPrefix(line, "fetch "):
			doFetch(node, owner, repo, identity)
			fmt.Println()
		case strings.HasPrefix(line, "push "):
			doPush(node, owner, repo, identity, line)
			fmt.Println()
		case line == "":
			return
		default:
			fatal("unknown command: %s", line)
		}
	}
}

func parseURL(url string) (owner, repo string) {
	// gitagentic://did:key:z6Mk.../repo-name
	url = strings.TrimPrefix(url, "gitagentic://")
	parts := strings.SplitN(url, "/", 2)
	if len(parts) != 2 {
		fatal("invalid URL format, expected gitagentic://did:key:.../repo")
	}
	return parts[0], parts[1]
}

func doPush(node, owner, repo string, id *auth.DID, line string) {
	// line: "push refs/heads/main:refs/heads/main"
	gitDir := os.Getenv("GIT_DIR")
	if gitDir == "" {
		gitDir = "."
	}

	// Pack all objects
	packData, err := packObjects(gitDir)
	if err != nil {
		fatal("pack: %v", err)
	}

	url := fmt.Sprintf("%s/api/v1/repos/%s/%s/git/receive-pack", node, owner, repo)
	req, err := http.NewRequest("POST", url, bytes.NewReader(packData))
	if err != nil {
		fatal("request: %v", err)
	}
	signRequest(req, id, packData)
	req.Header.Set("Content-Type", "application/x-git-packfile")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fatal("push: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		fatal("push failed (%d): %s", resp.StatusCode, body)
	}
	fmt.Fprintf(os.Stderr, "ok %s/%s\n", owner, repo)
}

func doFetch(node, owner, repo string, id *auth.DID) {
	gitDir := os.Getenv("GIT_DIR")
	if gitDir == "" {
		gitDir = "."
	}

	url := fmt.Sprintf("%s/api/v1/repos/%s/%s/git/upload-pack", node, owner, repo)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fatal("request: %v", err)
	}
	signRequest(req, id, nil)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fatal("fetch: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		fatal("fetch failed (%d): %s", resp.StatusCode, body)
	}

	packData, err := io.ReadAll(resp.Body)
	if err != nil {
		fatal("read pack: %v", err)
	}

	if err := unpackObjects(gitDir, packData); err != nil {
		fatal("unpack: %v", err)
	}
}

func packObjects(gitDir string) ([]byte, error) {
	revList := exec.Command("git", "rev-list", "--objects", "--all")
	revList.Env = append(os.Environ(), "GIT_DIR="+gitDir)

	packCmd := exec.Command("git", "pack-objects", "--stdout")
	packCmd.Env = append(os.Environ(), "GIT_DIR="+gitDir)

	var err error
	packCmd.Stdin, err = revList.StdoutPipe()
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	packCmd.Stdout = &out

	if err := packCmd.Start(); err != nil {
		return nil, err
	}
	if err := revList.Run(); err != nil {
		return nil, err
	}
	if err := packCmd.Wait(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func unpackObjects(gitDir string, data []byte) error {
	cmd := exec.Command("git", "unpack-objects")
	cmd.Env = append(os.Environ(), "GIT_DIR="+gitDir)
	cmd.Stdin = bytes.NewReader(data)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w", out, err)
	}
	return nil
}

// signRequest adds DID signature headers for authentication.
func signRequest(req *http.Request, id *auth.DID, body []byte) {
	ts := fmt.Sprintf("%d", time.Now().Unix())
	msg := req.Method + req.URL.Path + ts
	if body != nil {
		msg += base64.RawURLEncoding.EncodeToString(body[:min(len(body), 64)])
	}
	sig := id.Sign([]byte(msg))

	req.Header.Set("X-DID", id.String())
	req.Header.Set("X-Timestamp", ts)
	req.Header.Set("X-Signature", base64.RawURLEncoding.EncodeToString(sig))
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "git-remote-gitagentic: "+format+"\n", args...)
	os.Exit(1)
}
