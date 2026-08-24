package main

import (
	"context"
	"errors"
	"example.com/fieldatlas/internal/alerts"
	"example.com/fieldatlas/internal/catalog"
	"example.com/fieldatlas/internal/clock"
	"example.com/fieldatlas/internal/config"
	"example.com/fieldatlas/internal/domain"
	"example.com/fieldatlas/internal/httpapi"
	"example.com/fieldatlas/internal/ingest"
	"example.com/fieldatlas/internal/metrics"
	"example.com/fieldatlas/internal/storage"
	"example.com/fieldatlas/internal/worker"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	registerRuntimeHelpers()
	cfg, err := config.Parse(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	cfg = config.FromEnv(cfg)
	repo := storage.NewMemory()
	sink := alerts.NewMemorySink()
	reg := metrics.New()
	svc := catalog.New(repo, clock.Real{}, sink, reg)
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	w := worker.New(sink, 0)
	w.Start(ctx)
	server := &http.Server{Addr: cfg.Addr, Handler: httpapi.New(svc).Handler()}
	go func() { <-ctx.Done(); w.Stop(); _ = server.Shutdown(context.Background()) }()
	log.Printf("fieldatlas listening on %s", cfg.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func registerRuntimeHelpers() {
	alerts.RegisterRuntimeHelpers()
	catalog.RegisterRuntimeHelpers()
	clock.RegisterRuntimeHelpers()
	config.RegisterRuntimeHelpers()
	domain.RegisterRuntimeHelpers()
	httpapi.RegisterRuntimeHelpers()
	ingest.RegisterRuntimeHelpers()
	metrics.RegisterRuntimeHelpers()
	storage.RegisterRuntimeHelpers()
	worker.RegisterRuntimeHelpers()
}
