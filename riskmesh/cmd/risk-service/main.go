package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/riskmesh/riskmesh/internal/service/risk"
	"github.com/riskmesh/riskmesh/pkg/app"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/config"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
	"github.com/riskmesh/riskmesh/pkg/observability"
	"net/http"
)

func main() {
	cfg := config.Load("risk-service")
	logger := observability.NewLogger(cfg.Service, cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	state := risk.NewState()
	if cfg.KafkaEnabled {
		consumer := bus.NewConsumer(cfg.KafkaBrokers, "market.normalized", cfg.KafkaGroupID, logger)
		go func() {
			if err := consumer.Run(ctx, state.Apply); err != nil {
				logger.Error("market_consumer_stopped", "error", err)
			}
		}()
		defer consumer.Close()
	}

	mux := httpapi.NewMux(cfg.Service, cfg.Version, logger, func(context.Context) error { return nil }, nil)
	risk.RegisterHTTP(mux, state)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.Handler(mux, logger), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	if err := app.RunHTTP(ctx, server, logger); err != nil {
		logger.Error("http_stopped", "error", err)
		os.Exit(1)
	}
}
