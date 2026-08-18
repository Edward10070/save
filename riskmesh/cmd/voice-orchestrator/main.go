package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/riskmesh/riskmesh/internal/service/voice"
	"github.com/riskmesh/riskmesh/pkg/app"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/config"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
	"github.com/riskmesh/riskmesh/pkg/observability"
)

func main() {
	cfg := config.Load("voice-orchestrator")
	logger := observability.NewLogger(cfg.Service, cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var publisher bus.Publisher = bus.NoopPublisher{}
	if cfg.KafkaEnabled {
		publisher = bus.NewKafkaPublisher(cfg.KafkaBrokers, logger)
	}
	repository, err := voice.NewMongoRepository(ctx, cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		logger.Error("mongo_startup_failed", "error", err)
		os.Exit(1)
	}
	service := voice.NewService(repository, voice.NewMemoryProvider(), publisher)
	defer func() { _ = service.Close(context.Background()) }()

	mux := httpapi.NewMuxWithOpenAPISpec(cfg.Service, cfg.Version, logger, service.Health, nil, voice.OpenAPISpec())
	voice.RegisterHTTP(mux, service)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.Handler(mux, logger), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	if err := app.RunHTTP(ctx, server, logger); err != nil {
		logger.Error("http_stopped", "error", err)
		os.Exit(1)
	}
}
