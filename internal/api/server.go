// Package api holds the HTTP layer. Phase 0: health endpoint only.
package api

import "net/http"

// NewHandler returns the root HTTP handler.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok\n")) // nothing useful to do if the client went away
	})
	return mux
}
