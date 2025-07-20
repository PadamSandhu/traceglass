package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/padamsandhu/traceglass/internal/analyzer"
	"github.com/padamsandhu/traceglass/internal/api"
	"github.com/padamsandhu/traceglass/internal/store"
)

func main() {
	addr := flag.String("addr", envOrDefault("TRACEGLASS_ADDR", ":4318"), "HTTP listen address")
	walPath := flag.String("wal", envOrDefault("TRACEGLASS_WAL", "traceglass.wal"), "JSONL WAL file path")
	capacity := flag.Int("capacity", envIntOrDefault("TRACEGLASS_CAPACITY", store.DefaultRingCapacity), "Max traces kept in ring store")
	nplusThreshold := flag.Int("nplus1-threshold", envIntOrDefault("TRACEGLASS_NPLUS1_THRESHOLD", analyzer.DefaultNPlusOneThreshold), "Minimum repeated SQL statements for N+1 detection")
	staticDir := flag.String("static-dir", envOrDefault("TRACEGLASS_STATIC_DIR", "web/dist"), "Directory of built frontend assets")
	flag.Parse()

	wal, err := store.OpenWAL(*walPath)
	if err != nil {
		log.Fatalf("open wal: %v", err)
	}
	defer wal.Close()

	st := store.NewRingStore(*capacity, *nplusThreshold, wal)
	if err := st.ReplayWAL(); err != nil {
		log.Fatalf("replay wal: %v", err)
	}

	info := st.Info()
	log.Printf("traceglass listening on %s (replayed %d traces, %d spans)", *addr, info.TraceCount, info.SpanCount)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           api.NewRouter(st, *staticDir),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
