package app

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"ip-api/internal/config"
	"ip-api/internal/logger"
	r "ip-api/internal/repository/redis"
	http_server "ip-api/internal/transport/http"

	"go.uber.org/zap"
)

type App struct {
	Cache  *r.RedisStorage
	Server *http.Server
	Port   int
}

func New(cfg *config.Config) (*App, error) {
	log := logger.Init(cfg.Environment)
	ctx := context.Background()

	redisClient, err := r.New(ctx, cfg)
	if err != nil {
		log.Error("cannot connect to redis: ", zap.Error(err))
	}

	return &App{
		Cache: redisClient,
		Port:  cfg.Port,
	}, nil
}

func (a *App) Run() error {
	ctx := context.Background()
	log := logger.Global().With(
		zap.String("component", "app"),
		zap.String("phase", "startup"),
	)
	ctx = logger.ContextWithLogger(ctx, log)

	go http_server.Run(ctx, a.Cache, a.Port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	sig := <-sigChan
	log.Info("received shutdown signal", zap.String("signal", sig.String()))

	log.Info("closing Redis connection...")
	if a.Cache != nil {
		if err := a.Cache.Close(); err != nil {
			log.Error("Redis connection close error", zap.Error(err))
		}
	}

	log.Info("application shutdown completed")

	return nil
}
