package raft

import raftpb "raftkv/proto"

func (n *Node) becomeLeader() {
	n.state = Leader
	for i := range n.peers {
		n.next[i], n.match[i] = n.end(), 0
	}
	// entry kosong, biar entry dari term lama ikut ter-commit
	n.log = append(n.log, Entry{Term: n.term})
	n.save()
}

// Propose cuma diterima leader. true belum berarti sudah committed.
func (n *Node) Propose(cmd []byte) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.stopped || n.state != Leader {
		return false
	}
	n.log = append(n.log, Entry{Term: n.term, Command: cmd})
	n.save()
	return true
}

func (n *Node) sendHeartbeats() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.stopped || n.state != Leader {
		return
	}
	term := n.term
	for i, p := range n.peers {
		old := n.next[i]
		next := max(old, n.base+1)
		req := &raftpb.AppendRequest{
			Term:         term,
			LeaderId:     n.id,
			PrevLogIndex: uint64(next - 1),
			PrevLogTerm:  n.at(next - 1).Term,
			Entries:      n.entriesFrom(next),
			LeaderCommit: uint64(n.commit),
		}
		if old <= n.base {
			req.Snapshot = n.data
		}
		go func() {
			res, err := p.AppendEntries(req)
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
			if n.state != Leader || n.term != term {
				return
			}
			if res.Success {
				m := int(req.PrevLogIndex) + len(req.Entries)
				if m > n.match[i] {
					n.match[i], n.next[i] = m, m+1
					n.advanceCommit()
				}
			} else if n.next[i] == old && old > 1 {
				n.next[i]--
			}
		}()
	}
}

func (n *Node) advanceCommit() {
	// cuma entry dari term sekarang yang dihitung mayoritasnya
	for idx := n.end() - 1; idx > n.commit && n.at(idx).Term == n.term; idx-- {
		count := 1
		for _, m := range n.match {
			if m >= idx {
				count++
			}
		}
		if count > (len(n.peers)+1)/2 {
			n.commit = idx
			n.applyCommitted()
			return
		}
	}
}

func (n *Node) HandleAppend(req *raftpb.AppendRequest) *raftpb.AppendResponse {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.stopped || req.Term < n.term {
		return &raftpb.AppendResponse{Term: n.term}
	}
	n.stepDown(req.Term)
	n.resetTimer()

	prev, entries := int(req.PrevLogIndex), req.Entries
	if len(req.Snapshot) > 0 && prev > n.commit {
		n.install(prev, req.PrevLogTerm, req.Snapshot)
	}
	if prev < n.base {
		skip := n.base - prev
		if skip > len(entries) {
			return &raftpb.AppendResponse{Term: n.term, Success: true}
		}
		prev, entries = n.base, entries[skip:]
	} else if prev >= n.end() || n.at(prev).Term != req.PrevLogTerm {
		return &raftpb.AppendResponse{Term: n.term}
	}

	changed := false
	for k, e := range entries {
		i := prev + 1 + k
		if i < n.end() {
			if n.at(i).Term == e.Term {
				continue
			}
			n.log = n.log[:i-n.base] // buang yang bentrok
		}
		n.log = append(n.log, Entry{Term: e.Term, Command: e.Command})
		changed = true
	}
	if changed {
		n.save()
	}
	if c := min(int(req.LeaderCommit), prev+len(entries)); c > n.commit {
		n.commit = c
		n.applyCommitted()
	}
	return &raftpb.AppendResponse{Term: n.term, Success: true}
}
