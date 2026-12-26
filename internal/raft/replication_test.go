package raft

import (
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"

	"raftkv/internal/transport"
)

func TestReplication(t *testing.T) {
	dir := t.TempDir()
	var mu sync.Mutex
	got := make([]string, 3)
	var nodes []*Node
	var servers []*grpc.Server
	var addrs []string

	for i := 0; i < 3; i++ {
		lis, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		id := fmt.Sprintf("node%d", i)
		n, err := New(id, filepath.Join(dir, id))
		if err != nil {
			t.Fatal(err)
		}
		n.OnApply(func(c []byte) {
			mu.Lock()
			defer mu.Unlock()
			got[i] += string(c) + ";"
		})
		gs := transport.Serve(lis, n)
		defer gs.Stop()
		defer n.Stop()
		nodes, servers, addrs = append(nodes, n), append(servers, gs), append(addrs, lis.Addr().String())
	}

	for i, n := range nodes {
		var peers []Peer
		for j, addr := range addrs {
			if i != j {
				p, err := transport.Dial(addr)
				if err != nil {
					t.Fatal(err)
				}
				defer p.Close()
				peers = append(peers, p)
			}
		}
		n.Start(peers)
	}

	wait := func(want string, skip int) {
		t.Helper()
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			mu.Lock()
			ok := true
			for i, g := range got {
				if i != skip && g != want {
					ok = false
				}
			}
			mu.Unlock()
			if ok {
				return
			}
		}
		mu.Lock()
		defer mu.Unlock()
		t.Fatalf("mau %q, dapat %s", want, strings.Join(got, " | "))
	}

	first := waitLeader(t, nodes, -1)
	if !nodes[first].Propose([]byte("a=1")) {
		t.Fatal("propose ditolak")
	}
	wait("a=1;", -1)

	nodes[first].Stop()
	servers[first].Stop()

	second := waitLeader(t, nodes, first)
	if !nodes[second].Propose([]byte("b=2")) {
		t.Fatal("propose ditolak")
	}
	wait("a=1;b=2;", first)
}
