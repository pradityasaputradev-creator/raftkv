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
	lastIndex, lastTerm := n.last()
	for _, p := range n.peers {
		go func(p Peer) {
			res, err := p.RequestVote(&raftpb.VoteRequest{Term: term, CandidateId: n.id, LastLogIndex: lastIndex, LastLogTerm: lastTerm})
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
				n.becomeLeader()
			}
		}(p)
	}
}

func (n *Node) HandleVote(req *raftpb.VoteRequest) *raftpb.VoteResponse {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.stopped {
		return &raftpb.VoteResponse{Term: n.term}
	}
	if req.Term > n.term {
		n.stepDown(req.Term)
	}
	index, term := n.last()
	upToDate := req.LastLogTerm > term || (req.LastLogTerm == term && req.LastLogIndex >= index)
	ok := req.Term == n.term && upToDate && (n.votedFor == "" || n.votedFor == req.CandidateId)
	if ok {
		n.votedFor = req.CandidateId
		n.save()
		n.resetTimer()
	}
	return &raftpb.VoteResponse{Term: n.term, VoteGranted: ok}
}
