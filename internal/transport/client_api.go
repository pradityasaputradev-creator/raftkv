package transport

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Command struct {
	ID    string
	Op    string // put, get, del
	Key   string
	Value string
}

type Result struct {
	Value string
	Found bool
}

var ErrNotLeader = errors.New("bukan leader")

func ClientHandler(do func(Command) (Result, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var c Command
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&c)
		if r.Method != http.MethodPost || err != nil || (c.Op != "put" && c.Op != "get" && c.Op != "del") {
			http.Error(w, "request salah", http.StatusBadRequest)
			return
		}
		res, err := do(c)
		switch {
		case errors.Is(err, ErrNotLeader):
			http.Error(w, err.Error(), http.StatusMisdirectedRequest)
		case err != nil:
			http.Error(w, err.Error(), http.StatusGatewayTimeout)
		default:
			json.NewEncoder(w).Encode(res)
		}
	})
}
