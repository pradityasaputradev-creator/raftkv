package transport

import (
    "net"
    "testing"

    raftpb "raftkv/proto"
)

type fakeNode struct{}

func (fakeNode) HandleVote(r *raftpb.VoteRequest) *raftpb.VoteResponse {
    return &raftpb.VoteResponse{Term: r.Term, VoteGranted: true}
}

func (fakeNode) HandleAppend(r *raftpb.AppendRequest) *raftpb.AppendResponse {
    return &raftpb.AppendResponse{Term: r.Term, Success: true}
}

func TestRequestVote(t *testing.T) {
    lis, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil {
        t.Fatal(err)
    }
    gs := Serve(lis, fakeNode{})
    defer gs.Stop()

    peer, err := Dial(lis.Addr().String())
    if err != nil {
        t.Fatal(err)
    }
    defer peer.Close()

    res, err := peer.RequestVote(&raftpb.VoteRequest{Term: 1, CandidateId: "node1"})
    if err != nil {
        t.Fatal(err)
    }
    if !res.VoteGranted || res.Term != 1 {
        t.Fatalf("respons salah: %v", res)
    }
}
