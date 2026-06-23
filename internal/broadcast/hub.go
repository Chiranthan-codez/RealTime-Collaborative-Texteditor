// Package broadcast implements a fan-out SSE hub.
// Each connected client gets its own buffered channel. A slow or
// full client is dropped from the current message (they reconnect
// and catch up via /api/since).
package broadcast

import (
	"log"
	"sync"

	"collab-sync/internal/crdt"
)

// Message is the SSE payload.
type Message struct {
	Type  string         `json:"type"`            // "op" | "snapshot" | "presence"
	Op    *crdt.Op       `json:"op,omitempty"`
	Extra map[string]any `json:"extra,omitempty"`
}

// Hub manages live SSE client connections.
type Hub struct {
	mu      sync.RWMutex
	clients map[string]chan Message
}

// New returns a ready Hub.
func New() *Hub {
	return &Hub{clients: make(map[string]chan Message)}
}

// Register creates a channel for clientID and returns it plus a cleanup func.
// Callers must invoke cleanup when the client disconnects.
func (h *Hub) Register(clientID string) (<-chan Message, func()) {
	ch := make(chan Message, 64)
	h.mu.Lock()
	h.clients[clientID] = ch
	h.mu.Unlock()

	cleanup := func() {
		h.mu.Lock()
		delete(h.clients, clientID)
		h.mu.Unlock()
		// Drain so senders don't block on a closed channel.
		for len(ch) > 0 {
			<-ch
		}
	}
	return ch, cleanup
}

// Broadcast sends msg to every client except originID.
// Non-blocking: a full client channel is skipped (client will catch up).
func (h *Hub) Broadcast(msg Message, originID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for id, ch := range h.clients {
		if id == originID {
			continue
		}
		select {
		case ch <- msg:
		default:
			log.Printf("hub: client %s channel full, dropping message", id)
		}
	}
}

// BroadcastAll sends to every client including the originator.
func (h *Hub) BroadcastAll(msg Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, ch := range h.clients {
		select {
		case ch <- msg:
		default:
		}
	}
}

// ClientCount is the number of currently-connected clients.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
