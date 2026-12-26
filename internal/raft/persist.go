package raft

import (
	"encoding/json"
	"os"
)

type persistent struct {
	Term     uint64
	VotedFor string
	Log      []Entry
	Base     int
	Snap     []byte
}

func (n *Node) load() error {
	b, err := os.ReadFile(n.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var p persistent
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	n.term, n.votedFor, n.log = p.Term, p.VotedFor, p.Log
	n.base, n.data = p.Base, p.Snap
	return nil
}

// dipanggil saat n.mu terkunci. Gagal simpan = fatal.
func (n *Node) save() {
	b, err := json.Marshal(persistent{n.term, n.votedFor, n.log, n.base, n.data})
	if err != nil {
		panic(err)
	}
	f, err := os.Create(n.path + ".tmp")
	if err != nil {
		panic(err)
	}
	if _, err := f.Write(b); err != nil {
		panic(err)
	}
	if err := f.Sync(); err != nil {
		panic(err)
	}
	f.Close()
	if err := os.Rename(n.path+".tmp", n.path); err != nil {
		panic(err)
	}
}
