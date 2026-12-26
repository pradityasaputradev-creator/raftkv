# raftkv

Distributed Key-Value Store with Raft consensus, written in Go.

## Progress
- [x] Fase 1: Storage + Write-Ahead Log
- [ ] Fase 2: RPC antar-node (gRPC selesai, API client menyusul)
- [x] Fase 3: Leader election
- [ ] Fase 4: Log replication
- [ ] Fase 5: Chaos testing + snapshot

## Test
    go test ./...
