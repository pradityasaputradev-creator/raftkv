# raftkv

![test](https://github.com/pradityasaputradev-creator/raftkv/actions/workflows/test.yml/badge.svg)

raftkv adalah distributed key-value store yang ditulis dengan Go. Data direplikasi ke 3 node memakai algoritma Raft yang diimplementasikan sendiri, sehingga tetap jalan saat 1 node mati.

## Arsitektur

```mermaid
flowchart LR
    C[Client] -->|HTTP| L[Leader]
    L -->|gRPC AppendEntries| F1[Follower 1]
    L -->|gRPC AppendEntries| F2[Follower 2]
```

## Fitur

- Leader election dan log replication
- Penyimpanan state Raft ke disk
- Snapshot dan log compaction
- Test network partition

## Menjalankan

    git clone https://github.com/pradityasaputradev-creator/raftkv.git
    cd raftkv

Tiga terminal untuk server:

    go run ./cmd/server -id 1
    go run ./cmd/server -id 2
    go run ./cmd/server -id 3

Terminal keempat:

    go run ./cmd/client put status aktif
    go run ./cmd/client get status

Tekan Ctrl+C di terminal leader, lalu jalankan `get` lagi.

## Test

    go test ./...

## Keterbatasan

Proyek belajar, belum untuk produksi.

- Seluruh log ditulis ulang tiap ada perubahan.
- Jumlah node tetap 3.
- Chaos test baru mencakup network partition.
- Retry client belum dicegah dari eksekusi dobel.

## Menjalankan dengan Docker

    docker compose up --build

Lalu di terminal lain:

    go run ./cmd/client put status aktif
    go run ./cmd/client get status
