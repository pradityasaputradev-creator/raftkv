package raft

type snap struct {
	base    int // index log[0]; semua sebelumnya sudah masuk snapshot
	data    []byte
	every   int
	take    func() []byte
	restore func([]byte)
}

// OnSnapshot dipanggil sebelum Start.
func (n *Node) OnSnapshot(take func() []byte, restore func([]byte)) {
	n.take, n.restore = take, restore
	n.commit, n.applied = n.base, n.base
	if len(n.data) > 0 {
		restore(n.data)
	}
}

func (n *Node) compact() {
	every := n.every
	if every == 0 {
		every = 100
	}
	if n.take == nil || n.applied-n.base < every {
		return
	}
	cut := n.applied - n.base
	n.data = n.take()
	n.log = append([]Entry{{Term: n.log[cut].Term}}, n.log[cut+1:]...)
	n.base = n.applied
	n.save()
}

// follower yang tertinggal jauh memasang snapshot dari leader
func (n *Node) install(index int, term uint64, data []byte) {
	log := []Entry{{Term: term}}
	if index < n.end() && n.at(index).Term == term {
		log = append(log, n.log[index-n.base+1:]...)
	}
	n.log, n.base, n.data = log, index, data
	n.commit, n.applied = index, index
	n.save()
	if n.restore != nil {
		n.restore(data)
	}
}
