package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/ArjitGopher/distributed-cache/internal/cache"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	replicas := flag.Int("replicas", 64, "virtual nodes per cache node")
	nodes := flag.String("nodes", "node-a,node-b,node-c", "comma-separated cache nodes")
	flag.Parse()

	store := cache.New(splitNodes(*nodes), *replicas)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /nodes", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"nodes": store.Nodes()})
	})
	mux.HandleFunc("/cache/", cacheHandler(store))

	log.Printf("distributed cache listening on %s", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}

func cacheHandler(store *cache.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/cache/")
		if key == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "key is required"})
			return
		}

		switch r.Method {
		case http.MethodPut, http.MethodPost:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "could not read body"})
				return
			}
			entry, ok := store.Put(key, string(body))
			if !ok {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "no cache nodes configured"})
				return
			}
			writeJSON(w, http.StatusCreated, entry)
		case http.MethodGet:
			entry, err := store.Get(key)
			if errors.Is(err, cache.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
				return
			}
			writeJSON(w, http.StatusOK, entry)
		case http.MethodDelete:
			if err := store.Delete(key); errors.Is(err, cache.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	}
}

func splitNodes(value string) []string {
	raw := strings.Split(value, ",")
	nodes := make([]string, 0, len(raw))
	for _, node := range raw {
		node = strings.TrimSpace(node)
		if node != "" {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write response: %v", err)
	}
}
