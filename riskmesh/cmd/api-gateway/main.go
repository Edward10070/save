package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/riskmesh/riskmesh/internal/service/incident"
	"github.com/riskmesh/riskmesh/internal/service/rpc"
	"github.com/riskmesh/riskmesh/pkg/app"
	"github.com/riskmesh/riskmesh/pkg/config"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
	"github.com/riskmesh/riskmesh/pkg/observability"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"net/http"
)

func main() {
	cfg := config.Load("api-gateway")
	logger := observability.NewLogger(cfg.Service, cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client, err := dialIncidentWithRetry(ctx, cfg.IncidentRPCAddr, logger)
	if err != nil {
		logger.Error("incident_rpc_unavailable", "error", err)
		os.Exit(1)
	}
	defer client.Close()

	mux := httpapi.NewMux(cfg.Service, cfg.Version, logger, func(context.Context) error { return nil }, nil)
	incident.NewHTTPHandler(client).Register(mux)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.Handler(mux, logger), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	if err := app.RunHTTP(ctx, server, logger); err != nil {
		logger.Error("http_stopped", "error", err)
		os.Exit(1)
	}
}

func dialIncidentWithRetry(ctx context.Context, address string, logger *slog.Logger) (*rpc.IncidentClient, error) {
	deadline := time.NewTimer(60 * time.Second)
	defer deadline.Stop()
	for {
		client, err := rpc.DialIncident(ctx, address)
		if err == nil {
			return client, nil
		}
		if status.Code(err) == codes.Canceled || ctx.Err() != nil {
			return nil, ctx.Err()
		}
		logger.Warn("incident_rpc_retry", "address", address, "error", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline.C:
			return nil, err
		case <-time.After(time.Second):
		}
	}
}
