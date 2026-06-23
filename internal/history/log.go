// Package history maintains the full ordered log of applied operations
// and provides non-destructive revert via replay on a fresh RGA.
package history

import (
	"fmt"
	"sync"

	"collab-sync/internal/crdt"
)

// Entry is one record in the history log.
type Entry struct {
	Index int     // 0-based position in the global log
	Op    crdt.Op // the operation
}

// Log is a thread-safe, append-only operation log.
type Log struct {
	mu      sync.RWMutex
	entries []Entry
}

// New returns an empty Log.
func New() *Log { return &Log{} }

// Append records op. Returns the entry's 0-based index.
func (l *Log) Append(op crdt.Op) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	idx := len(l.entries)
	l.entries = append(l.entries, Entry{Index: idx, Op: op})
	return idx
}

// Len returns the number of recorded operations.
func (l *Log) Len() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.entries)
}

// All returns a copy of all entries.
func (l *Log) All() []Entry {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Entry, len(l.entries))
	copy(out, l.entries)
	return out
}

// Since returns entries whose Index is strictly > afterIndex.
// Used by reconnecting clients to catch up.
func (l *Log) Since(afterIndex int) []Entry {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if afterIndex+1 >= len(l.entries) {
		return nil
	}
	src := l.entries[afterIndex+1:]
	out := make([]Entry, len(src))
	copy(out, src)
	return out
}

// RevertTo replays the first targetIndex+1 ops on a fresh RGA and
// returns it. Non-destructive: the caller's live RGA and log are unchanged.
func (l *Log) RevertTo(targetIndex int) (*crdt.RGA, error) {
	l.mu.RLock()
	entries := make([]Entry, len(l.entries))
	copy(entries, l.entries)
	l.mu.RUnlock()

	if targetIndex < 0 || targetIndex >= len(entries) {
		return nil, fmt.Errorf("revert index %d out of range [0, %d)", targetIndex, len(entries))
	}

	fresh := crdt.New()
	for _, e := range entries[:targetIndex+1] {
		if err := fresh.Apply(e.Op); err != nil {
			return nil, fmt.Errorf("replay failed at index %d: %w", e.Index, err)
		}
	}
	return fresh, nil
}

// TextAt returns the document text after the op at targetIndex.
func (l *Log) TextAt(targetIndex int) (string, error) {
	rga, err := l.RevertTo(targetIndex)
	if err != nil {
		return "", err
	}
	return rga.Text(), nil
}
