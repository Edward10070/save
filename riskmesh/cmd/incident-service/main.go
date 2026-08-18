package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/riskmesh/riskmesh/gen/incident/v1"
	"github.com/riskmesh/riskmesh/internal/service/incident"
	"github.com/riskmesh/riskmesh/internal/service/incident/store"
	"github.com/riskmesh/riskmesh/internal/service/rpc"
	"github.com/riskmesh/riskmesh/pkg/app"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/config"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
	"github.com/riskmesh/riskmesh/pkg/observability"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	cfg := config.Load("incident-service")
	logger := observability.NewLogger(cfg.Service, cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	repo, err := store.NewMongoIncidentRepository(ctx, cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		logger.Error("mongo_startup_failed", "error", err)
		os.Exit(1)
	}

	var publisher bus.Publisher = bus.NoopPublisher{}
	if cfg.KafkaEnabled {
		publisher = bus.NewKafkaPublisher(cfg.KafkaBrokers, logger)
	}
	service := incident.NewService(repo, publisher)
	defer func() { _ = service.Close(context.Background()) }()

	mux := httpapi.NewMux(cfg.Service, cfg.Version, logger, func(ctx context.Context) error {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		return service.Ping(pingCtx)
	}, nil)
	incident.NewHTTPHandler(service).Register(mux)
	httpServer := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.Handler(mux, logger), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}

	listener, err := net.Listen("tcp", cfg.RPCAddr)
	if err != nil {
		logger.Error("rpc_listen_failed", "error", err)
		os.Exit(1)
	}
	grpcServer := grpc.NewServer()
	incidentv1.RegisterIncidentServiceServer(grpcServer, rpc.NewIncidentServer(service))
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	go func() {
		logger.Info("grpc_listening", "address", cfg.RPCAddr)
		if err := grpcServer.Serve(listener); err != nil {
			logger.Error("grpc_stopped", "error", err)
		}
	}()

	if err := app.RunHTTP(ctx, httpServer, logger); err != nil {
		logger.Error("http_stopped", "error", err)
		grpcServer.GracefulStop()
		os.Exit(1)
	}
	grpcServer.GracefulStop()
}
