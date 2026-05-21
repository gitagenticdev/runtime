// Package main implements the HTTP + SSE API server.
//
// The API exposes node status, repo metadata, and live network events
// to clients (CLI, Playground, web frontends).
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
)

var version = "dev"

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"version": version,
		})
	})

	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"name":    "gitagentic-runtime",
			"version": version,
			"docs":    "https://gitagentic.dev/how-it-works",
		})
	})

	log.Printf("gitagentic-api %s listening on %s", version, *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}
