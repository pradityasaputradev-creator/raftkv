package raft

import (
    "encoding/json"
    "os"
)

type persistent struct {
    Term     uint64
    VotedFor string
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
    n.term, n.votedFor = p.Term, p.VotedFor
    return nil
}

// dipanggil saat n.mu terkunci. Gagal simpan = fatal.
func (n *Node) save() {
    b, err := json.Marshal(persistent{n.term, n.votedFor})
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
