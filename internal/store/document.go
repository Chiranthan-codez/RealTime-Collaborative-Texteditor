// Package store ties together the CRDT, causal buffer, history log, and
// SSE broadcast hub into a single Document that HTTP handlers use.
package store

import (
	"collab-sync/internal/broadcast"
	"collab-sync/internal/crdt"
	"collab-sync/internal/history"
)

// Document is the server-side representation of one collaborative document.
type Document struct {
	ID  string
	buf *crdt.CausalBuffer
	log *history.Log
	hub *broadcast.Hub
}

// New creates a Document with an empty RGA.
func New(id string) *Document {
	return &Document{
		ID:  id,
		buf: crdt.NewCausalBuffer(crdt.New()),
		log: history.New(),
		hub: broadcast.New(),
	}
}

// Apply integrates a client op, records applied ops in history, and
// broadcasts each to all other connected clients.
// Returns the ops that were actually applied (≥0; may flush buffered ops).
func (d *Document) Apply(op crdt.Op, originClientID string) []crdt.Op {
	applied := d.buf.Submit(op)
	for i := range applied {
		d.log.Append(applied[i])
		a := applied[i] // copy for closure / pointer safety
		d.hub.Broadcast(broadcast.Message{Type: "op", Op: &a}, originClientID)
	}
	return applied
}

// Text returns the current visible document text.
func (d *Document) Text() string { return d.buf.RGA().Text() }

// History returns all log entries.
func (d *Document) History() []history.Entry { return d.log.All() }

// HistorySince returns entries whose index is > afterIndex.
func (d *Document) HistorySince(afterIndex int) []history.Entry {
	return d.log.Since(afterIndex)
}

// TextAt returns the document text after the op at history index idx.
func (d *Document) TextAt(idx int) (string, error) { return d.log.TextAt(idx) }

// Hub returns the broadcast hub (for SSE registration).
func (d *Document) Hub() *broadcast.Hub { return d.hub }

// LogLen returns the number of recorded operations.
func (d *Document) LogLen() int { return d.log.Len() }

// AfterPos returns the CRDT Timestamp just before visible position pos.
// Used by the server to answer /api/after-pos queries.
func (d *Document) AfterPos(pos int) crdt.Timestamp {
	return d.buf.RGA().AfterPos(pos)
}

// NodeAt returns the CRDT Timestamp of the node at visible position pos.
// Used by the server to answer /api/node-at queries.
func (d *Document) NodeAt(pos int) (crdt.Timestamp, error) {
	return d.buf.RGA().NodeAt(pos)
}
