package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	userv1 "github.com/riskmesh/riskmesh/gen/user/v1"
	"github.com/riskmesh/riskmesh/internal/service/rpc"
	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/app"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/cache"
	"github.com/riskmesh/riskmesh/pkg/config"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
	"github.com/riskmesh/riskmesh/pkg/observability"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
)

func main() {
	cfg := config.Load("user-service")
	logger := observability.NewLogger(cfg.Service, cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	repository, err := user.NewMongoRepository(ctx, cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		logger.Error("mongo_startup_failed", "error", err)
		os.Exit(1)
	}
	var publisher bus.Publisher = bus.NoopPublisher{}
	if cfg.KafkaEnabled {
		publisher = bus.NewKafkaPublisher(cfg.KafkaBrokers, logger)
	}
	var readCache user.UserReadCache
	var redisClient *redis.Client
	var userCache *cache.TwoLevel[string, user.User]
	if cfg.RedisEnabled {
		redisClient = redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := redisClient.Ping(pingCtx).Err()
		cancel()
		if err != nil {
			logger.Warn("redis_cache_disabled", "address", cfg.RedisAddr, "error", err)
			_ = redisClient.Close()
			redisClient = nil
		} else {
			userCache = cache.NewTwoLevel[string, user.User](cache.NewRedisBackend(redisClient), func(key string) string { return key }, cache.Options[user.User]{Prefix: "riskmesh:user", L1TTL: 5 * time.Second, L2TTL: 30 * time.Second, L1MaxEntries: 50_000, DoubleDeleteDelay: 300 * time.Millisecond, Logger: logger})
			readCache = userCache
			defer redisClient.Close()
			defer userCache.Close()
		}
	}
	service := user.NewServiceWithCacheAndFriends(repository, repository, publisher, readCache, repository)
	defer func() { _ = service.Close(context.Background()) }()

	mux := httpapi.NewMuxWithOpenAPISpec(cfg.Service, cfg.Version, logger, func(ctx context.Context) error {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		return service.Ping(pingCtx)
	}, nil, user.OpenAPISpec())
	user.NewHTTPHandler(service, cfg.UserBootstrapToken, cfg.AuthSecret).Register(mux)
	httpServer := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.Handler(mux, logger), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}

	listener, err := net.Listen("tcp", cfg.RPCAddr)
	if err != nil {
		logger.Error("rpc_listen_failed", "error", err)
		os.Exit(1)
	}
	grpcServer := grpc.NewServer(
		grpc.MaxConcurrentStreams(1024),
		grpc.MaxRecvMsgSize(1<<20),
		grpc.MaxSendMsgSize(4<<20),
		grpc.KeepaliveParams(keepalive.ServerParameters{MaxConnectionIdle: 30 * time.Minute, Time: 2 * time.Minute, Timeout: 20 * time.Second}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{MinTime: 30 * time.Second, PermitWithoutStream: true}),
	)
	userv1.RegisterUserServiceServer(grpcServer, rpc.NewUserServer(service))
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
