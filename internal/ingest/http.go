package ingest

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/jmeekerdev/niriban/internal/event"
)

const (
	maxBodyBytes   = 256 << 10
	maxBatchEvents = 500
)

type batch struct {
	Events []event.Wire `json:"events"`
}

// HTTPHandler serves the extension endpoint: POST /v1/events and GET /v1/ping, both bearer-authenticated.
func (in *Ingester) HTTPHandler(token string, uid int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /v1/events", func(w http.ResponseWriter, r *http.Request) {
		var b batch
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		if len(b.Events) > maxBatchEvents {
			http.Error(w, "batch too large", http.StatusRequestEntityTooLarge)
			return
		}
		accepted := 0
		for _, ev := range b.Events {
			if in.Accept(BrowserPolicy, ev, uid) == nil {
				accepted++
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]int{"accepted": accepted, "rejected": len(b.Events) - accepted})
	})
	return guard(token, mux)
}

// guard enforces the bearer token and refuses requests from web pages (only extension origins may call).
func guard(token string, next http.Handler) http.Handler {
	want := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if o := r.Header.Get("Origin"); o != "" && !isExtensionOrigin(o) {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isExtensionOrigin(o string) bool {
	return strings.HasPrefix(o, "chrome-extension://") || strings.HasPrefix(o, "moz-extension://")
}
