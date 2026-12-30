package server

import (
	"encoding/json"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/zhannurr-png/assignment2/internal/model"
	"github.com/zhannurr-png/assignment2/internal/store"
)

type Server struct {
	store    *store.Store[string, string]
	requests atomic.Int64
	started  time.Time
}

func NewServer(store *store.Store[string, string]) *Server {
	return &Server{store: store, started: time.Now()}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /data", s.createPair)
	mux.HandleFunc("GET /data", s.listPairs)
	mux.HandleFunc("GET /data/{key}", s.getPair)
	mux.HandleFunc("DELETE /data/{key}", s.deletePair)
	mux.HandleFunc("GET /stats", s.getStats)
	mux.HandleFunc("/data", methodNotAllowed("GET, POST"))
	mux.HandleFunc("/data/{key}", methodNotAllowed("GET, DELETE"))
	mux.HandleFunc("/stats", methodNotAllowed("GET"))
	mux.HandleFunc("/", notFound)
	return s.countRequests(mux)
}

func (s *Server) countRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) Stats() model.Stats {
	return model.Stats{
		Requests:      s.requests.Load(),
		Keys:          s.store.Len(),
		UptimeSeconds: int64(time.Since(s.started).Seconds()),
	}
}

func (s *Server) createPair(w http.ResponseWriter, r *http.Request) {
	var p model.Pair
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if p.Key == "" || p.Value == "" {
		writeError(w, http.StatusBadRequest, "key and value are required")
		return
	}
	s.store.Set(p.Key, p.Value)
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) listPairs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Snapshot())
}

func (s *Server) getPair(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	value, ok := s.store.Get(key)
	if !ok {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}
	writeJSON(w, http.StatusOK, model.Pair{Key: key, Value: value})
}

func (s *Server) deletePair(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !s.store.Delete(key) {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": key})
}

func (s *Server) getStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Stats())
}

func methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "path not found")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("write response:", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, model.ErrorResponse{Error: msg})
}
