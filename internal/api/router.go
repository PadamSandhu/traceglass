package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/padamsandhu/traceglass/internal/otlp"
	"github.com/padamsandhu/traceglass/internal/store"
)

func NewRouter(st *store.RingStore, staticDir string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)

	r.Post("/v1/traces", func(w http.ResponseWriter, req *http.Request) {
		spans, err := otlp.DecodeTraceRequest(req.Body)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := st.IngestSpans(spans); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"partialSuccess": map[string]any{},
			"acceptedSpans":  len(spans),
		})
	})

	r.Post("/v1/logs", func(w http.ResponseWriter, req *http.Request) {
		logs, err := otlp.DecodeLogsRequest(req.Body)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := st.IngestLogs(logs); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"partialSuccess": map[string]any{},
			"acceptedLogs":   len(logs),
		})
	})

	r.Get("/api/health", func(w http.ResponseWriter, req *http.Request) {
		info := st.Info()
		writeJSON(w, http.StatusOK, map[string]any{
			"status":     "ok",
			"traceCount": info.TraceCount,
			"spanCount":  info.SpanCount,
			"logCount":   info.LogCount,
			"capacity":   info.Capacity,
		})
	})

	return r
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}
