package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/padamsandhu/traceglass/internal/otlp"
	"github.com/padamsandhu/traceglass/internal/store"
)

func NewRouter(st *store.RingStore, staticDir string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(corsMiddleware)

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

	r.Get("/api/traces", func(w http.ResponseWriter, req *http.Request) {
		q := req.URL.Query()
		filter := store.TraceFilter{
			Service:        q.Get("service"),
			SQLFingerprint: q.Get("sqlFingerprint"),
		}
		if minRaw := strings.TrimSpace(q.Get("minDurationMs")); minRaw != "" {
			if parsed, err := strconv.ParseFloat(minRaw, 64); err == nil && parsed >= 0 {
				filter.MinDurationMs = parsed
			}
		}
		if errRaw := strings.TrimSpace(q.Get("hasError")); errRaw != "" {
			if parsed, err := strconv.ParseBool(errRaw); err == nil {
				filter.HasError = &parsed
			}
		}
		if nplusRaw := strings.TrimSpace(q.Get("hasNPlusOne")); nplusRaw != "" {
			if parsed, err := strconv.ParseBool(nplusRaw); err == nil {
				filter.HasNPlusOne = &parsed
			}
		}
		if limitRaw := strings.TrimSpace(q.Get("limit")); limitRaw != "" {
			if parsed, err := strconv.Atoi(limitRaw); err == nil && parsed > 0 {
				filter.Limit = parsed
			}
		}

		traces := st.ListTraces(filter)
		writeJSON(w, http.StatusOK, map[string]any{
			"traces": traces,
			"total":  len(traces),
		})
	})

	r.Get("/api/traces/{traceId}", func(w http.ResponseWriter, req *http.Request) {
		traceID := chi.URLParam(req, "traceId")
		tr, ok := st.GetTrace(traceID)
		if !ok {
			writeJSONError(w, http.StatusNotFound, "trace not found")
			return
		}
		writeJSON(w, http.StatusOK, tr)
	})

	r.Get("/api/services/stats", func(w http.ResponseWriter, req *http.Request) {
		stats := st.ServiceStats()
		writeJSON(w, http.StatusOK, map[string]any{
			"services": stats,
		})
	})

	r.Delete("/api/traces", func(w http.ResponseWriter, req *http.Request) {
		if err := st.Clear(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"cleared": true,
		})
	})

	if staticDir != "" {
		if info, err := os.Stat(staticDir); err == nil && info.IsDir() {
			fileServer := http.FileServer(http.Dir(staticDir))
			r.NotFound(func(w http.ResponseWriter, req *http.Request) {
				cleaned := filepath.Clean(req.URL.Path)
				target := filepath.Join(staticDir, cleaned)
				if st, err := os.Stat(target); err == nil && !st.IsDir() {
					fileServer.ServeHTTP(w, req)
					return
				}
				w.Header().Set("Cache-Control", "no-cache")
				http.ServeFile(w, req, filepath.Join(staticDir, "index.html"))
			})
		}
	}

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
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
