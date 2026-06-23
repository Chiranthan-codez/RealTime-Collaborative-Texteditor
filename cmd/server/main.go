package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"collab-sync/internal/broadcast"
	"collab-sync/internal/crdt"
	"collab-sync/internal/store"
)

// ── Server ─────────────────────────────────────────────────────────────────────

type Server struct {
	doc *store.Document
}

func NewServer(docID string) *Server {
	return &Server{doc: store.New(docID)}
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/doc", s.handleGetDoc)
	mux.HandleFunc("POST /api/op", s.handleOp)
	mux.HandleFunc("GET /api/history", s.handleHistory)
	mux.HandleFunc("GET /api/revert/{index}", s.handleRevert)
	mux.HandleFunc("GET /api/since/{index}", s.handleSince)
	mux.HandleFunc("GET /api/stream/{clientID}", s.handleStream)
	mux.HandleFunc("GET /", s.handleUI)

	s.registerPosHandlers(mux) // /api/after-pos/{pos} and /api/node-at/{pos}

	return cors(mux)
}

// ── Handlers ───────────────────────────────────────────────────────────────────

func (s *Server) handleGetDoc(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"text":    s.doc.Text(),
		"logLen":  s.doc.LogLen(),
		"clients": s.doc.Hub().ClientCount(),
	})
}

type opRequest struct {
	ClientID string  `json:"clientId"`
	Op       crdt.Op `json:"op"`
}

func (s *Server) handleOp(w http.ResponseWriter, r *http.Request) {
	var req opRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.ClientID == "" {
		http.Error(w, "clientId required", http.StatusBadRequest)
		return
	}
	applied := s.doc.Apply(req.Op, req.ClientID)
	writeJSON(w, map[string]any{
		"applied": applied,
		"text":    s.doc.Text(),
		"logLen":  s.doc.LogLen(),
	})
}

type wireEntry struct {
	Index int     `json:"index"`
	Op    crdt.Op `json:"op"`
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	entries := s.doc.History()
	out := make([]wireEntry, len(entries))
	for i, e := range entries {
		out[i] = wireEntry{Index: e.Index, Op: e.Op}
	}
	writeJSON(w, out)
}

func (s *Server) handleRevert(w http.ResponseWriter, r *http.Request) {
	idx, err := strconv.Atoi(r.PathValue("index"))
	if err != nil {
		http.Error(w, "invalid index", http.StatusBadRequest)
		return
	}
	text, err := s.doc.TextAt(idx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"index": idx, "text": text})
}

func (s *Server) handleSince(w http.ResponseWriter, r *http.Request) {
	idx, err := strconv.Atoi(r.PathValue("index"))
	if err != nil {
		http.Error(w, "invalid index", http.StatusBadRequest)
		return
	}
	entries := s.doc.HistorySince(idx)
	out := make([]wireEntry, len(entries))
	for i, e := range entries {
		out[i] = wireEntry{Index: e.Index, Op: e.Op}
	}
	writeJSON(w, out)
}

// handleStream upgrades the connection to SSE, sends an immediate snapshot,
// then streams live ops until the client disconnects.
func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	clientID := r.PathValue("clientID")
	if clientID == "" {
		http.Error(w, "clientID required", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	// Send snapshot immediately so the client has current state on connect/reconnect.
	snap, _ := json.Marshal(broadcast.Message{
		Type:  "snapshot",
		Extra: map[string]any{"text": s.doc.Text(), "logLen": s.doc.LogLen()},
	})
	fmt.Fprintf(w, "data: %s\n\n", snap)
	flusher.Flush()

	// Register with the hub; this blocks until the client disconnects.
	ch, cleanup := s.doc.Hub().Register(clientID)
	defer cleanup()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			data, err := json.Marshal(msg)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

func (s *Server) handleUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, uiHTML)
}

// ── Helpers ────────────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func cors(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// ── Entry point ────────────────────────────────────────────────────────────────

func main() {
	srv := NewServer("doc-1")
	addr := ":8080"
	log.Printf("collab-sync listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, srv.routes()))
}
