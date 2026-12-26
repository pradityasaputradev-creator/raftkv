package raft

import raftpb "raftkv/proto"

type Entry struct {
	Term    uint64
	Command []byte
}

// OnApply dipanggil sebelum Start. fn tidak boleh memanggil method Node.
func (n *Node) OnApply(fn func([]byte)) { n.apply = fn }

func (n *Node) at(i int) Entry { return n.log[i-n.base] }

// end = index entry berikutnya
func (n *Node) end() int { return n.base + len(n.log) }

func (n *Node) last() (uint64, uint64) {
	i := n.end() - 1
	return uint64(i), n.at(i).Term
}

func (n *Node) entriesFrom(i int) []*raftpb.LogEntry {
	var out []*raftpb.LogEntry
	for _, e := range n.log[i-n.base:] {
		out = append(out, &raftpb.LogEntry{Term: e.Term, Command: e.Command})
	}
	return out
}

func (n *Node) applyCommitted() {
	for n.applied < n.commit {
		n.applied++
		if c := n.at(n.applied).Command; len(c) > 0 && n.apply != nil {
			n.apply(c)
		}
	}
	n.compact()
}
