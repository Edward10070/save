package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/riskmesh/riskmesh/internal/service/market"
	"github.com/riskmesh/riskmesh/pkg/app"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/config"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
	"github.com/riskmesh/riskmesh/pkg/observability"
	"net/http"
)

func main() {
	cfg := config.Load("market-service")
	logger := observability.NewLogger(cfg.Service, cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var publisher bus.Publisher = bus.NoopPublisher{}
	if cfg.KafkaEnabled {
		publisher = bus.NewKafkaPublisher(cfg.KafkaBrokers, logger)
	}
	service := market.NewService(publisher)
	defer service.Close()

	mux := httpapi.NewMux(cfg.Service, cfg.Version, logger, service.Health, nil)
	market.RegisterHTTP(mux, service)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.Handler(mux, logger), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	if err := app.RunHTTP(ctx, server, logger); err != nil {
		logger.Error("http_stopped", "error", err)
		os.Exit(1)
	}
}
