package raft

import (
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"raftkv/internal/transport"
	raftpb "raftkv/proto"
)

type gate struct {
	Peer
	off *atomic.Bool
}

func (g gate) RequestVote(r *raftpb.VoteRequest) (*raftpb.VoteResponse, error) {
	if g.off.Load() {
		return nil, errors.New("putus")
	}
	return g.Peer.RequestVote(r)
}

func (g gate) AppendEntries(r *raftpb.AppendRequest) (*raftpb.AppendResponse, error) {
	if g.off.Load() {
		return nil, errors.New("putus")
	}
	return g.Peer.AppendEntries(r)
}

func TestSnapshot(t *testing.T) {
	dir := t.TempDir()
	var mu sync.Mutex
	got := make([]string, 3)
	var nodes []*Node
	var addrs []string
	open, cut := &atomic.Bool{}, &atomic.Bool{}
	cut.Store(true)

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
		n.every = 5
		n.OnApply(func(c []byte) {
			mu.Lock()
			defer mu.Unlock()
			got[i] += string(c) + ";"
		})
		n.OnSnapshot(func() []byte {
			mu.Lock()
			defer mu.Unlock()
			return []byte(got[i])
		}, func(b []byte) {
			mu.Lock()
			defer mu.Unlock()
			got[i] = string(b)
		})
		gs := transport.Serve(lis, n)
		defer gs.Stop()
		defer n.Stop()
		nodes, addrs = append(nodes, n), append(addrs, lis.Addr().String())
	}

	for i, n := range nodes {
		var peers []Peer
		for j, addr := range addrs {
			if i == j {
				continue
			}
			p, err := transport.Dial(addr)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			off := open
			if i == 2 || j == 2 {
				off = cut
			}
			peers = append(peers, gate{p, off})
		}
		n.Start(peers)
	}

	wait := func(want string, count int) {
		t.Helper()
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			mu.Lock()
			ok := true
			for _, g := range got[:count] {
				ok = ok && g == want
			}
			mu.Unlock()
			if ok {
				return
			}
		}
		mu.Lock()
		defer mu.Unlock()
		t.Fatalf("data belum sama: %q", got)
	}

	leader := nodes[waitLeader(t, nodes, 2)]
	want := ""
	for i := 0; i < 20; i++ {
		c := fmt.Sprint(i)
		if !leader.Propose([]byte(c)) {
			t.Fatal("propose ditolak")
		}
		want += c + ";"
	}
	wait(want, 2)

	leader.mu.Lock()
	base := leader.base
	leader.mu.Unlock()
	if base == 0 {
		t.Fatal("log belum dipangkas")
	}

	cut.Store(false)
	wait(want, 3)
}
