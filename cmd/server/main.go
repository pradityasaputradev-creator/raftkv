package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"raftkv/internal/raft"
	"raftkv/internal/storage"
	"raftkv/internal/transport"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	id := flag.Int("id", 1, "nomor node: 1, 2, atau 3")
	flag.Parse()
	if *id < 1 || *id > 3 {
		log.Fatal("id harus 1, 2, atau 3")
	}
	name := fmt.Sprintf("node%d", *id)
	check(os.MkdirAll("data", 0o755))

	// Store dibangun ulang dari log Raft tiap server nyala
	os.Remove("data/" + name + ".wal")
	store, err := storage.Open("data/" + name + ".wal")
	check(err)
	node, err := raft.New(name, "data/"+name+".raft")
	check(err)

	var mu sync.Mutex
	waiters := map[string]chan transport.Result{}

	node.OnApply(func(b []byte) {
		var c transport.Command
		check(json.Unmarshal(b, &c))
		var res transport.Result
		switch c.Op {
		case "put":
			check(store.Put(c.Key, c.Value))
		case "del":
			check(store.Delete(c.Key))
		case "get":
			res.Value, res.Found = store.Get(c.Key)
		}
		mu.Lock()
		defer mu.Unlock()
		if ch, ok := waiters[c.ID]; ok {
			ch <- res
		}
	})

	node.OnSnapshot(store.Dump, func(b []byte) { check(store.Load(b)) })

	lis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", bind(), 5000+*id))
	check(err)
	transport.Serve(lis, node)

	var peers []raft.Peer
	for i := 1; i <= 3; i++ {
		if i != *id {
			p, err := transport.Dial(fmt.Sprintf("%s:%d", host(i), 5000+i))
			check(err)
			peers = append(peers, p)
		}
	}
	node.Start(peers)

	go func() {
		names := []string{"follower", "candidate", "LEADER"}
		last := raft.State(-1)
		for range time.Tick(200 * time.Millisecond) {
			if s, term := node.Status(); s != last {
				last = s
				log.Printf("%s: %s (term %d)", name, names[s], term)
			}
		}
	}()

	do := func(c transport.Command) (transport.Result, error) {
		b := make([]byte, 8)
		rand.Read(b)
		c.ID = fmt.Sprintf("%x", b)

		ch := make(chan transport.Result, 1)
		mu.Lock()
		waiters[c.ID] = ch
		mu.Unlock()
		defer func() {
			mu.Lock()
			delete(waiters, c.ID)
			mu.Unlock()
		}()

		data, err := json.Marshal(c)
		if err != nil {
			return transport.Result{}, err
		}
		if !node.Propose(data) {
			return transport.Result{}, transport.ErrNotLeader
		}
		select {
		case res := <-ch:
			return res, nil
		case <-time.After(2 * time.Second):
			return transport.Result{}, errors.New("belum terkonfirmasi")
		}
	}

	check(http.ListenAndServe(fmt.Sprintf("%s:%d", bind(), 8000+*id), withStatus(*id, node, transport.ClientHandler(do))))
}
