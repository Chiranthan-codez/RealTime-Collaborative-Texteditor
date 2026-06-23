package main

// pos_handlers.go — HTTP endpoints that translate cursor positions
// (visible character indices) into CRDT node timestamps.
//
// The browser tracks cursor position as an integer offset into the
// visible text. The CRDT needs a Timestamp to identify the predecessor
// node (for insert) or the target node (for delete). These two endpoints
// bridge that gap without requiring a full JS RGA replica.

import (
	"net/http"
	"strconv"
)

// registerPosHandlers wires /api/after-pos/{pos} and /api/node-at/{pos}
// into an existing ServeMux. Called from routes().
func (s *Server) registerPosHandlers(mux *http.ServeMux) {
	// GET /api/after-pos/{pos}
	// Returns the Timestamp of the node just before visible index pos.
	// Response: {"after": {"seq":N,"siteID":"..."}}
	mux.HandleFunc("GET /api/after-pos/{pos}", func(w http.ResponseWriter, r *http.Request) {
		pos, err := strconv.Atoi(r.PathValue("pos"))
		if err != nil {
			http.Error(w, "invalid pos", http.StatusBadRequest)
			return
		}
		after := s.doc.AfterPos(pos)
		writeJSON(w, map[string]any{"after": after})
	})

	// GET /api/node-at/{pos}
	// Returns the Timestamp of the visible node at index pos.
	// Response: {"nodeID": {"seq":N,"siteID":"..."}}
	mux.HandleFunc("GET /api/node-at/{pos}", func(w http.ResponseWriter, r *http.Request) {
		pos, err := strconv.Atoi(r.PathValue("pos"))
		if err != nil {
			http.Error(w, "invalid pos", http.StatusBadRequest)
			return
		}
		nodeID, err := s.doc.NodeAt(pos)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"nodeID": nodeID})
	})
}
