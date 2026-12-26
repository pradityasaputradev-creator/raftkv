package raft

import (
	"math/rand"
	"sync"
	"time"

	raftpb "raftkv/proto"
)

type State int

const (
	Follower State = iota
	Candidate
	Leader
)

type Peer interface {
	RequestVote(*raftpb.VoteRequest) (*raftpb.VoteResponse, error)
	AppendEntries(*raftpb.AppendRequest) (*raftpb.AppendResponse, error)
}

type Node struct {
	snap
	mu        sync.Mutex
	id        string
	path      string
	peers     []Peer
	state     State
	term      uint64
	votedFor  string
	lastHeard time.Time
	timeout   time.Duration
	stopped   bool
	stop      chan struct{}

	log             []Entry
	commit, applied int
	next, match     []int
	apply           func([]byte)
}

func New(id, path string) (*Node, error) {
	n := &Node{id: id, path: path, stop: make(chan struct{})}
	n.resetTimer()
	err := n.load()
	if len(n.log) == 0 {
		n.log = []Entry{{}} // index 0 cuma penanda
	}
	return n, err
}

func (n *Node) Start(peers []Peer) {
	n.mu.Lock()
	n.peers = peers
	n.next, n.match = make([]int, len(peers)), make([]int, len(peers))
	n.resetTimer()
	n.mu.Unlock()
	go n.run()
}

func (n *Node) Stop() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.stopped {
		n.stopped = true
		close(n.stop)
	}
}

func (n *Node) Status() (State, uint64) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.state, n.term
}

func (n *Node) resetTimer() {
	n.lastHeard = time.Now()
	n.timeout = time.Duration(150+rand.Intn(150)) * time.Millisecond
}

func (n *Node) run() {
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	var lastBeat time.Time
	for {
		select {
		case <-n.stop:
			return
		case <-tick.C:
		}
		n.mu.Lock()
		leader := n.state == Leader
		expired := time.Since(n.lastHeard) > n.timeout
		n.mu.Unlock()

		if leader {
			if time.Since(lastBeat) >= 50*time.Millisecond {
				lastBeat = time.Now()
				n.sendHeartbeats()
			}
		} else if expired {
			n.startElection()
		}
	}
}

func (n *Node) Commit() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.commit
}
