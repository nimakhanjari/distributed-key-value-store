# Distributed Key-Value Store

## Overview

A three-replica key-value store written in Go for studying consistency and failure behavior. It supports eventual and strong write modes, asynchronous replication, versioned values, majority acknowledgement, latency measurement, and Last-Write-Wins conflict resolution.

## Methodology

Each replica exposes an HTTP/JSON API and is configured independently. Eventual writes return after the local update and replicate asynchronously; strong writes require a majority. The included scenarios exercise convergence, replica failure, concurrent writes, and artificial delay.

## Results

Recorded experiment outputs are preserved under `results/`. The supplied summary reports millisecond-scale local operations and shows the expected stale-read/convergence trade-off when replication delay is introduced. These are coursework measurements, not production benchmarks.

## How to Run

Requires Go. From the repository root, start three terminals:

```bash
go run ./replica -config configs/replica1.json
go run ./replica -config configs/replica2.json
go run ./replica -config configs/replica3.json
```

Then run the client with `go run ./client` and follow its prompts. Configuration and internal component notes are available in the subdirectory READMEs.

## Skills Demonstrated

Distributed consistency, replication, concurrent Go services, HTTP APIs, failure experiments, conflict resolution, and performance measurement.

## Limitations

This is an educational system: it does not implement durable storage, leader election, formal consensus, authenticated transport, or clock synchronization.

## Verification and consistency scope

Run `go test ./...` for the store regression tests (version ordering, timestamp conflict resolution, and replica-ID tie-breaking). The API term `strong` means the project's primary-routed, majority-acknowledged write mode; it is not a guarantee of linearizability or consensus. Primary reads use local state, and failed writes are not rolled back on peers.
