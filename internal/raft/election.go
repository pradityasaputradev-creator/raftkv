package raft

import raftpb "raftkv/proto"

// dipanggil saat n.mu terkunci
func (n *Node) stepDown(term uint64) {
    if n.state == Leader {
        n.resetTimer()
    }
    n.state = Follower
    if term > n.term {
        n.term, n.votedFor = term, ""
        n.save()
    }
}

func (n *Node) startElection() {
    n.mu.Lock()
    defer n.mu.Unlock()
    if n.stopped || n.state == Leader {
        return
    }
    n.state = Candidate
    n.term++
    n.votedFor = n.id
    n.save()
    n.resetTimer()

    term, votes := n.term, 1
    for _, p := range n.peers {
        go func(p Peer) {
            res, err := p.RequestVote(&raftpb.VoteRequest{Term: term, CandidateId: n.id})
            if err != nil {
                return
            }
            n.mu.Lock()
            defer n.mu.Unlock()
            if n.stopped {
                return
            }
            if res.Term > n.term {
                n.stepDown(res.Term)
                return
            }
            if n.state != Candidate || n.term != term || !res.VoteGranted {
                return
            }
            votes++
            if votes > (len(n.peers)+1)/2 {
                n.state = Leader
            }
        }(p)
    }
}

func (n *Node) sendHeartbeats() {
    n.mu.Lock()
    defer n.mu.Unlock()
    if n.stopped || n.state != Leader {
        return
    }
    term := n.term
    for _, p := range n.peers {
        go func(p Peer) {
            res, err := p.AppendEntries(&raftpb.AppendRequest{Term: term, LeaderId: n.id})
            if err != nil {
                return
            }
            n.mu.Lock()
            defer n.mu.Unlock()
            if !n.stopped && res.Term > n.term {
                n.stepDown(res.Term)
            }
        }(p)
    }
}

// cek kelengkapan log calon leader ditambahkan di Fase 4
func (n *Node) HandleVote(req *raftpb.VoteRequest) *raftpb.VoteResponse {
    n.mu.Lock()
    defer n.mu.Unlock()
    if n.stopped {
        return &raftpb.VoteResponse{Term: n.term}
    }
    if req.Term > n.term {
        n.stepDown(req.Term)
    }
    ok := req.Term == n.term && (n.votedFor == "" || n.votedFor == req.CandidateId)
    if ok {
        n.votedFor = req.CandidateId
        n.save()
        n.resetTimer()
    }
    return &raftpb.VoteResponse{Term: n.term, VoteGranted: ok}
}

func (n *Node) HandleAppend(req *raftpb.AppendRequest) *raftpb.AppendResponse {
    n.mu.Lock()
    defer n.mu.Unlock()
    if n.stopped || req.Term < n.term {
        return &raftpb.AppendResponse{Term: n.term}
    }
    n.stepDown(req.Term)
    n.resetTimer()
    return &raftpb.AppendResponse{Term: n.term, Success: true}
}
