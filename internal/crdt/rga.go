// Package crdt implements a Replicated Growable Array (RGA) CRDT for
// collaborative text editing. RGA is a sequence CRDT where each character
// is given a globally-unique, causally-ordered identifier (Timestamp).
//
// Convergence guarantee: for any two replicas that have processed the
// same multiset of operations (in any order), their visible sequences are
// identical. Proven in crdt_convergence_test.go.
//
// References:
//   - Roh et al. "Replicated abstract data types" (2011) — original RGA
//   - Shapiro et al. "A comprehensive study of CRDTs" (2011)
package crdt

import (
	"fmt"
	"strings"
	"sync"
)

// ── Timestamp ──────────────────────────────────────────────────────────────────

// Timestamp is a Lamport-style, globally-unique node identifier.
// Two timestamps are compared first by Seq (logical clock), then by
// SiteID to break ties. Higher = more-recently inserted = goes LEFT
// (RGA inserts right-to-left among concurrent siblings so the newest
// character appears first, which matches user intuition).
type Timestamp struct {
	Seq    uint64 `json:"seq"`
	SiteID string `json:"siteID"`
}

var ZeroTimestamp = Timestamp{}

func (t Timestamp) IsZero() bool { return t == ZeroTimestamp }

// Less reports whether t is causally/lexicographically before other.
func (t Timestamp) Less(other Timestamp) bool {
	if t.Seq != other.Seq {
		return t.Seq < other.Seq
	}
	return t.SiteID < other.SiteID
}

func (t Timestamp) String() string {
	return fmt.Sprintf("%s@%d", t.SiteID, t.Seq)
}

// ── Op ─────────────────────────────────────────────────────────────────────────

// OpKind is either insert or delete.
type OpKind string

const (
	OpInsert OpKind = "insert"
	OpDelete OpKind = "delete"
)

// Op is a single, immutable CRDT operation.
//
//   - Insert: place Value after the node identified by After.
//     After == ZeroTimestamp means "insert at the beginning".
//   - Delete: tombstone the node identified by ID.
type Op struct {
	Kind   OpKind    `json:"kind"`
	ID     Timestamp `json:"id"`    // this node's identity
	After  Timestamp `json:"after"` // predecessor (insert only)
	Value  rune      `json:"value"` // character (insert only)
	SiteID string    `json:"siteId"`
}

func (o Op) String() string {
	if o.Kind == OpInsert {
		return fmt.Sprintf("INS(%s after=%s val=%q)", o.ID, o.After, o.Value)
	}
	return fmt.Sprintf("DEL(%s)", o.ID)
}

// ── Internal node ──────────────────────────────────────────────────────────────

type node struct {
	id      Timestamp
	value   rune
	deleted bool
	next    *node
}

// ── RGA ────────────────────────────────────────────────────────────────────────

// RGA is the replicated sequence. Safe for concurrent use.
type RGA struct {
	mu   sync.RWMutex
	head *node            // sentinel; id == ZeroTimestamp
	idx  map[Timestamp]*node
}

// New returns an empty RGA with a sentinel head.
func New() *RGA {
	sentinel := &node{id: ZeroTimestamp}
	return &RGA{
		head: sentinel,
		idx:  map[Timestamp]*node{ZeroTimestamp: sentinel},
	}
}

// Apply integrates an Op. Idempotent and commutative.
func (r *RGA) Apply(op Op) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch op.Kind {
	case OpInsert:
		return r.applyInsert(op)
	case OpDelete:
		return r.applyDelete(op)
	default:
		return fmt.Errorf("unknown op kind: %s", op.Kind)
	}
}

func (r *RGA) applyInsert(op Op) error {
	// Idempotency.
	if _, exists := r.idx[op.ID]; exists {
		return nil
	}
	prev, ok := r.idx[op.After]
	if !ok {
		return fmt.Errorf("causal dependency missing: after=%s", op.After)
	}

	// RGA tie-breaking among concurrent inserts at the same position:
	// walk past right-neighbours that have a GREATER timestamp (they win
	// the left position). This gives a total deterministic order.
	for prev.next != nil && prev.next.id.Less(op.ID) == false {
		// next.id >= op.ID  → next was inserted at the same or later logical
		// time and wins the left slot; keep walking.
		if prev.next.id == op.ID {
			// Exact duplicate – already handled above, but guard anyway.
			return nil
		}
		prev = prev.next
	}

	n := &node{id: op.ID, value: op.Value, next: prev.next}
	prev.next = n
	r.idx[op.ID] = n
	return nil
}

func (r *RGA) applyDelete(op Op) error {
	n, ok := r.idx[op.ID]
	if !ok {
		return fmt.Errorf("delete target not found: %s", op.ID)
	}
	n.deleted = true
	return nil
}

// Text returns the current visible string.
func (r *RGA) Text() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var sb strings.Builder
	for cur := r.head.next; cur != nil; cur = cur.next {
		if !cur.deleted {
			sb.WriteRune(cur.value)
		}
	}
	return sb.String()
}

// NodeSnapshot is an exported view of one RGA node.
type NodeSnapshot struct {
	ID      Timestamp
	Value   rune
	Deleted bool
}

// Nodes returns all nodes (including tombstones) in linked-list order.
func (r *RGA) Nodes() []NodeSnapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []NodeSnapshot
	for cur := r.head.next; cur != nil; cur = cur.next {
		out = append(out, NodeSnapshot{ID: cur.id, Value: cur.value, Deleted: cur.deleted})
	}
	return out
}

// ── Position helpers (server-side) ─────────────────────────────────────────────

// AfterPos returns the Timestamp of the node just BEFORE visible index pos.
// pos=0  → ZeroTimestamp (insert at head).
// pos=n  → id of the n-th visible character.
func (r *RGA) AfterPos(pos int) Timestamp {
	r.mu.RLock()
	defer r.mu.RUnlock()
	after := ZeroTimestamp
	seen := 0
	for cur := r.head.next; cur != nil; cur = cur.next {
		if seen == pos {
			break
		}
		if !cur.deleted {
			after = cur.id
			seen++
		}
	}
	return after
}

// NodeAt returns the Timestamp of the node at visible index pos (0-based).
func (r *RGA) NodeAt(pos int) (Timestamp, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	seen := 0
	for cur := r.head.next; cur != nil; cur = cur.next {
		if !cur.deleted {
			if seen == pos {
				return cur.id, nil
			}
			seen++
		}
	}
	return ZeroTimestamp, fmt.Errorf("position %d out of range (len=%d)", pos, seen)
}
