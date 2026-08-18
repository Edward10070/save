package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/riskmesh/riskmesh/internal/service/im"
	"github.com/riskmesh/riskmesh/internal/service/rpc"
	"github.com/riskmesh/riskmesh/pkg/app"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/config"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
	"github.com/riskmesh/riskmesh/pkg/observability"
)

func main() {
	cfg := config.Load("im-gateway")
	logger := observability.NewLogger(cfg.Service, cfg.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	imClient, err := dialIMWithRetry(ctx, cfg.IMRPCAddr, logger)
	if err != nil {
		logger.Error("im_rpc_startup_failed", "error", err)
		os.Exit(1)
	}
	defer imClient.Close()
	var presenceStore im.PresenceStore
	var redisClient *redis.Client
	if cfg.RedisEnabled {
		redisClient = redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := redisClient.Ping(pingCtx).Err()
		cancel()
		if err != nil {
			logger.Warn("redis_presence_disabled", "address", cfg.RedisAddr, "error", err)
			_ = redisClient.Close()
			redisClient = nil
		} else {
			presenceStore = im.NewRedisPresenceStore(redisClient, "riskmesh:im:presence", im.DefaultPresenceTTL)
			defer redisClient.Close()
		}
	}
	hub := im.NewHubWithPresence(logger, presenceStore)
	var commandPublisher bus.Publisher
	if cfg.KafkaEnabled {
		commandPublisher = bus.NewKafkaPublisher(cfg.KafkaBrokers, logger)
		defer commandPublisher.Close()
	}
	gateway := im.NewGatewayWithPublisher(hub, imClient, commandPublisher)
	if cfg.KafkaEnabled {
		consumer := bus.NewConsumerLatest(cfg.KafkaBrokers, im.EventsTopic, "im-gateway-"+uuid.NewString(), logger)
		defer consumer.Close()
		go func() {
			if err := consumer.Run(ctx, gateway.HandleEvent); err != nil {
				logger.Error("im_event_consumer_stopped", "error", err)
			}
		}()
	}
	mux := httpapi.NewMux(cfg.Service, cfg.Version, logger, func(context.Context) error { return nil }, nil)
	mux.Handle("GET /ws", gateway)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.Handler(mux, logger), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	if err := app.RunHTTP(ctx, server, logger); err != nil {
		logger.Error("http_stopped", "error", err)
		os.Exit(1)
	}
}

func dialIMWithRetry(ctx context.Context, address string, logger *slog.Logger) (*rpc.IMClient, error) {
	var lastErr error
	for attempt := 0; attempt < 30; attempt++ {
		client, err := rpc.DialIM(ctx, address)
		if err == nil {
			return client, nil
		}
		lastErr = err
		logger.Warn("im_rpc_unavailable", "address", address, "attempt", attempt+1, "error", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return nil, lastErr
}
