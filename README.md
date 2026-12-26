# raftkv

Distributed Key-Value Store with Raft consensus, written in Go.

## Progress
- [x] Fase 1: Storage + Write-Ahead Log
- [x] Fase 2: RPC antar-node + client API
- [x] Fase 3: Leader election
- [x] Fase 4: Log replication
- [x] Fase 5: Chaos testing + snapshot

## Test
    go test ./...

## Menjalankan

Tiga terminal untuk server:

    go run ./cmd/server -id 1
    go run ./cmd/server -id 2
    go run ./cmd/server -id 3

Terminal keempat:

    go run ./cmd/client put buah mangga
    go run ./cmd/client get buah

## Keterbatasan

- Seluruh log ditulis ulang tiap ada perubahan.
- Jumlah node tetap 3.
- Chaos test baru mencakup network partition.
- Retry client belum dicegah dari eksekusi dobel.
