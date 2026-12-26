package main

import (
	"encoding/json"
	"net/http"

	"raftkv/internal/raft"
)

func withStatus(id int, node *raft.Node, api http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, _ *http.Request) {
		state, term := node.Status()
		json.NewEncoder(w).Encode(map[string]any{
			"id":     id,
			"state":  []string{"follower", "candidate", "leader"}[state],
			"term":   term,
			"commit": node.Commit(),
		})
	})
	mux.Handle("/", api)
	return mux
}
