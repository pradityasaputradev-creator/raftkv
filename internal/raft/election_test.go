package raft

import (
    "fmt"
    "net"
    "path/filepath"
    "testing"
    "time"

    "google.golang.org/grpc"

    "raftkv/internal/transport"
)

func waitLeader(t *testing.T, nodes []*Node, skip int) int {
    t.Helper()
    for end := time.Now().Add(3 * time.Second); time.Now().Before(end); {
        time.Sleep(100 * time.Millisecond)
        var found []int
        for i, n := range nodes {
            if s, _ := n.Status(); i != skip && s == Leader {
                found = append(found, i)
            }
        }
        if len(found) == 1 {
            return found[0]
        }
    }
    t.Fatal("leader tidak terpilih")
    return -1
}

func TestElection(t *testing.T) {
    dir := t.TempDir()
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
        gs := transport.Serve(lis, n)
        defer gs.Stop()
        defer n.Stop()
        nodes = append(nodes, n)
        servers = append(servers, gs)
        addrs = append(addrs, lis.Addr().String())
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
            peers = append(peers, p)
        }
        n.Start(peers)
    }

    first := waitLeader(t, nodes, -1)
    _, oldTerm := nodes[first].Status()
    nodes[first].Stop()
    servers[first].Stop()

    second := waitLeader(t, nodes, first)
    if _, term := nodes[second].Status(); term <= oldTerm {
        t.Fatalf("term harus naik: %d -> %d", oldTerm, term)
    }
}
