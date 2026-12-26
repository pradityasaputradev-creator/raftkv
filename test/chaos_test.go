package test

import (
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"raftkv/internal/raft"
	"raftkv/internal/transport"
	raftpb "raftkv/proto"
)

type network struct {
	mu  sync.Mutex
	cut [3]bool
}

func (n *network) down(a, b int) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.cut[a] || n.cut[b]
}

func (n *network) set(i int, v bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.cut[i] = v
}

type link struct {
	raft.Peer
	net      *network
	from, to int
}

var errCut = errors.New("jaringan putus")

func (l link) RequestVote(r *raftpb.VoteRequest) (*raftpb.VoteResponse, error) {
	if l.net.down(l.from, l.to) {
		return nil, errCut
	}
	return l.Peer.RequestVote(r)
}

func (l link) AppendEntries(r *raftpb.AppendRequest) (*raftpb.AppendResponse, error) {
	if l.net.down(l.from, l.to) {
		return nil, errCut
	}
	return l.Peer.AppendEntries(r)
}

func TestPartition(t *testing.T) {
	dir := t.TempDir()
	netw := &network{}
	var mu sync.Mutex
	got := make([]string, 3)
	var nodes []*raft.Node
	var addrs []string

	for i := 0; i < 3; i++ {
		lis, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		id := fmt.Sprintf("node%d", i)
		n, err := raft.New(id, filepath.Join(dir, id))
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
		nodes, addrs = append(nodes, n), append(addrs, lis.Addr().String())
	}

	for i, n := range nodes {
		var peers []raft.Peer
		for j, addr := range addrs {
			if i != j {
				p, err := transport.Dial(addr)
				if err != nil {
					t.Fatal(err)
				}
				defer p.Close()
				peers = append(peers, link{p, netw, i, j})
			}
		}
		n.Start(peers)
	}

	until := func(msg string, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if ok() {
				return
			}
		}
		mu.Lock()
		defer mu.Unlock()
		t.Fatalf("%s, data: %s", msg, strings.Join(got, " | "))
	}
	leader := func(skip int) int {
		found := -1
		until("leader tidak terpilih", func() bool {
			for i, n := range nodes {
				if s, _ := n.Status(); i != skip && s == raft.Leader {
					found = i
					return true
				}
			}
			return false
		})
		return found
	}
	have := func(want string, skip int) func() bool {
		return func() bool {
			mu.Lock()
			defer mu.Unlock()
			for i, g := range got {
				if i != skip && g != want {
					return false
				}
			}
			return true
		}
	}

	old := leader(-1)
	nodes[old].Propose([]byte("a=1"))
	until("a=1 tidak tersebar", have("a=1;", -1))

	netw.set(old, true)
	nodes[old].Propose([]byte("basi")) // tidak boleh pernah ter-commit

	next := leader(old)
	nodes[next].Propose([]byte("b=2"))
	until("mayoritas gagal menulis", have("a=1;b=2;", old))
	mu.Lock()
	stale := got[old]
	mu.Unlock()
	if stale != "a=1;" {
		t.Fatalf("node terisolasi tidak boleh commit: %q", stale)
	}

	netw.set(old, false)
	until("node lama tidak menyusul", have("a=1;b=2;", -1))
}
