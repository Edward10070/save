package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	imv1 "github.com/riskmesh/riskmesh/gen/im/v1"
	"github.com/riskmesh/riskmesh/internal/service/im"
	"github.com/riskmesh/riskmesh/internal/service/rpc"
	"github.com/riskmesh/riskmesh/pkg/app"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/config"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
	"github.com/riskmesh/riskmesh/pkg/observability"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
)

func main() {
	cfg := config.Load("im-service")
	logger := observability.NewLogger(cfg.Service, cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	repository, err := im.NewMongoRepository(ctx, cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		logger.Error("mongo_startup_failed", "error", err)
		os.Exit(1)
	}
	userClient, err := dialUserWithRetry(ctx, cfg.UserRPCAddr, logger)
	if err != nil {
		_ = repository.Close(context.Background())
		logger.Error("user_rpc_startup_failed", "error", err)
		os.Exit(1)
	}
	defer userClient.Close()
	var publisher bus.Publisher = bus.NoopPublisher{}
	var commandConsumer *bus.Consumer
	if cfg.KafkaEnabled {
		publisher = bus.NewKafkaPublisher(cfg.KafkaBrokers, logger)
		commandConsumer = bus.NewConsumer(cfg.KafkaBrokers, im.CommandsTopic, cfg.KafkaGroupID+"-im-service", logger)
		defer commandConsumer.Close()
	}
	service := im.NewService(repository, userClient, publisher, logger)
	defer func() { _ = service.Close(context.Background()) }()
	if commandConsumer != nil {
		go func() {
			if err := commandConsumer.Run(ctx, service.HandleCommand); err != nil {
				logger.Error("im_command_consumer_stopped", "error", err)
			}
		}()
	}

	mux := httpapi.NewMuxWithOpenAPISpec(cfg.Service, cfg.Version, logger, func(ctx context.Context) error {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		return service.Ping(pingCtx)
	}, nil, im.OpenAPISpec())
	im.NewHTTPHandler(service).Register(mux)
	httpServer := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.Handler(mux, logger), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}

	listener, err := net.Listen("tcp", cfg.RPCAddr)
	if err != nil {
		logger.Error("rpc_listen_failed", "error", err)
		os.Exit(1)
	}
	grpcServer := grpc.NewServer(grpc.MaxConcurrentStreams(1024), grpc.MaxRecvMsgSize(1<<20), grpc.MaxSendMsgSize(4<<20), grpc.KeepaliveParams(keepalive.ServerParameters{MaxConnectionIdle: 30 * time.Minute, Time: 2 * time.Minute, Timeout: 20 * time.Second}), grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{MinTime: 30 * time.Second, PermitWithoutStream: true}))
	imv1.RegisterIMServiceServer(grpcServer, rpc.NewIMServer(service))
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	go func() {
		logger.Info("grpc_listening", "address", cfg.RPCAddr)
		if err := grpcServer.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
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

func dialUserWithRetry(ctx context.Context, address string, logger *slog.Logger) (*rpc.UserClient, error) {
	var lastErr error
	for attempt := 0; attempt < 30; attempt++ {
		client, err := rpc.DialUser(ctx, address)
		if err == nil {
			return client, nil
		}
		lastErr = err
		logger.Warn("user_rpc_unavailable", "address", address, "attempt", attempt+1, "error", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return nil, lastErr
}
