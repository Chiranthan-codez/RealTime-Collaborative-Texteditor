# collab-sync — RGA CRDT collaborative editor

A from-scratch real-time collaborative text editor built in pure Go, implementing
a **Replicated Growable Array (RGA)** CRDT with causal buffering, full op history,
time-travel revert, and HTTP+SSE real-time broadcast.

---

## Architecture

```
cmd/server/
  main.go          HTTP handlers, SSE stream, CORS
  pos_handlers.go  /api/after-pos and /api/node-at endpoints
  ui.go            Embedded single-page frontend

internal/
  crdt/
    rga.go         RGA CRDT core (Timestamp, Op, RGA, AfterPos, NodeAt)
    causal_buffer.go  Buffers out-of-order ops until dependencies arrive
    rga_test.go    Convergence proof + 10 correctness tests + benchmarks

  history/
    log.go         Append-only op log; non-destructive RevertTo

  broadcast/
    hub.go         Fan-out SSE hub; buffered channels; client registration

  store/
    document.go    Ties RGA + causal buffer + log + hub into Document
```

---

## Running

```bash
# Requires Go 1.22+
go run ./cmd/server

# Open in two browser tabs:
open http://localhost:8080
```

---

## Tests

```bash
# All tests (includes 120-permutation convergence proof)
go test ./...

# Verbose
go test ./internal/crdt/... -v

# Benchmarks
go test ./internal/crdt/... -bench=. -benchmem
```

### Test coverage

| Test | What it proves |
|---|---|
| `TestInsertSequential` | Basic insert-after ordering |
| `TestDeleteTombstone` | Tombstones exclude chars from text |
| `TestIdempotentInsert/Delete` | Re-applying ops is safe |
| `TestConvergence_TwoConcurrentInserts` | 2! = 2 orderings converge |
| `TestConvergence_ThreeSites` | 3! = 6 orderings converge |
| **`TestConvergence_InterleavedEdits`** | **5! = 120 orderings converge** (formal proof) |
| `TestConvergence_RandomStress` | 4 op sets × all permutations |
| `TestCausalBuffer_OutOfOrderDelivery` | Out-of-order delivery is buffered and flushed |
| `TestAfterPos` / `TestNodeAt` | Position→Timestamp translation |
| `TestTimestampOrdering` | Tie-breaking total order |

---

## API

| Method | Path | Description |
|---|---|---|
| GET | `/api/doc` | Current text, op count, connected clients |
| POST | `/api/op` | Apply a CRDT op `{clientId, op}` |
| GET | `/api/history` | All ops in log order |
| GET | `/api/revert/{n}` | Text snapshot after op #n (non-destructive) |
| GET | `/api/since/{n}` | Ops with index > n (reconnect catch-up) |
| GET | `/api/after-pos/{n}` | Timestamp just before visible position n |
| GET | `/api/node-at/{n}` | Timestamp of visible node at position n |
| GET | `/api/stream/{clientID}` | SSE stream (snapshot + live ops) |
| GET | `/` | Demo UI |

---

## How the RGA works

Each character is a **node** with a globally-unique `Timestamp{Seq, SiteID}`.

**Insert**: place a new node after a predecessor identified by timestamp.
Concurrent inserts at the same position are ordered by timestamp
(higher Seq first, then lexicographic SiteID) — giving a **deterministic
total order** independent of delivery order.

**Delete**: mark a node as a tombstone. Tombstoned nodes remain in the
linked list so concurrent inserts that reference them as predecessors
still have a valid anchor.

**Convergence**: because the tie-breaking rule is a total order on
timestamps, every replica that has processed the same *multiset* of
operations arrives at the same linked-list, and therefore the same
visible text. Proven by exhaustive permutation in `TestConvergence_InterleavedEdits`.

---

## Offline / reconnect flow

1. User clicks **Go offline** in the UI — ops are queued locally.
2. Meanwhile other clients keep editing; the server's RGA advances.
3. User clicks **Reconnect & Flush**:
   - The client calls `GET /api/since/{lastKnownLogLen}` to fetch missed ops.
   - The client replays them on its local shadow.
   - The queued ops are sent to `POST /api/op` one by one.
   - The causal buffer on the server handles any that arrive before their predecessors.
4. Both client and server converge to the same final text.

---

## Extending to structured documents

Replace `rune` with a `Cell` value (spreadsheet) or `Node` value (tree).
The RGA positions and tie-breaking logic are identical; only the payload
changes. For nested lists, each list item can itself be an RGA sequence.

## Adding presence

Add a `presence` SSE message type. Clients send cursor position via
`POST /api/presence`; the server broadcasts to all others without writing
to the history log. No CRDT needed — last-write-wins per client is fine.
