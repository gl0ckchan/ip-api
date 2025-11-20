package http_server

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"ip-api/api/handler"
	"ip-api/internal/logger"
	repository_redis "ip-api/internal/repository/redis"

	"go.uber.org/zap"
)

func Run(ctx context.Context, cache *repository_redis.RedisStorage, port int) {
	log := logger.LoggerFromContext(ctx)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /check_ip", handler.CheckIP(cache))
	mux.HandleFunc("GET /get_stats", handler.GetStats(cache))

	wrappedMux := loggingMiddleware(ctx, mux)

	log.Info("server listening at", zap.Int("port", port))
	httpAddress := ":" + strconv.Itoa(port)
	if err := http.ListenAndServe(httpAddress, wrappedMux); err != nil {
		log.Error("http server failed", zap.Error(err))
	}
}

func loggingMiddleware(ctx context.Context, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log := logger.LoggerFromContext(ctx)

		log = log.With(
			zap.String("url", r.URL.Path),
			zap.String("ip", r.RemoteAddr),
			zap.String("method", r.Method),
		)

		log.Info("request started")

		start := time.Now()
		next.ServeHTTP(w, r.WithContext(ctx))
		duration := time.Since(start)

		log.Info("request completed", zap.Duration("duration", duration))
	})
}
