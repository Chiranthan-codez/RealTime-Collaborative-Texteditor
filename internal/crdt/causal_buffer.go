// causal_buffer.go
//
// CausalBuffer wraps an RGA and holds ops whose "after" predecessor has not
// yet been applied. Once the dependency arrives, buffered ops are retried
// in FIFO order until no further progress is possible.
//
// This is what makes offline-then-reconnect correct: the client ships all
// locally-buffered ops on reconnect; the server buffers any whose
// predecessors haven't arrived yet, then flushes them in causal order.
package crdt

import "sync"

// CausalBuffer is safe for concurrent use.
type CausalBuffer struct {
	mu      sync.Mutex
	rga     *RGA
	pending []Op
}

// NewCausalBuffer wraps rga.
func NewCausalBuffer(rga *RGA) *CausalBuffer {
	return &CausalBuffer{rga: rga}
}

// RGA returns the underlying RGA (for read-only access).
func (b *CausalBuffer) RGA() *RGA { return b.rga }

// Submit tries to apply op; if a dependency is missing the op is buffered.
// After every successful apply, pending ops are retried. Returns the list
// of ops that were actually applied (for broadcasting and history logging).
func (b *CausalBuffer) Submit(op Op) []Op {
	b.mu.Lock()
	defer b.mu.Unlock()

	applied := b.tryApply(op)
	for {
		progress := false
		next := b.pending[:0]
		for _, p := range b.pending {
			if a := b.tryApply(p); len(a) > 0 {
				applied = append(applied, a...)
				progress = true
			} else {
				next = append(next, p)
			}
		}
		b.pending = next
		if !progress {
			break
		}
	}
	return applied
}

func (b *CausalBuffer) tryApply(op Op) []Op {
	if err := b.rga.Apply(op); err != nil {
		b.pending = append(b.pending, op)
		return nil
	}
	return []Op{op}
}

// PendingCount is the number of buffered (unresolvable) ops.
func (b *CausalBuffer) PendingCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.pending)
}
