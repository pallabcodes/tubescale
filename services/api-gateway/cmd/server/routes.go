package main

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tubescale/pkg/circuitbreaker"
	"github.com/tubescale/pkg/graceful"
	"github.com/tubescale/pkg/logger"
	"github.com/tubescale/pkg/middleware"
	"github.com/tubescale/pkg/proxy"
	internalConfig "github.com/tubescale/services/api-gateway/internal/config"
	"go.uber.org/zap"
)

func setupRoutes(r *gin.Engine, cfg internalConfig.Config, log *logger.Logger) {
	proxyHandler := proxy.NewProxy(log.GetZapLogger())

	proxyHandler.RegisterService(proxy.ServiceConfig{
		Name: "metadata", BaseURL: "http://localhost:3001", Timeout: 5 * time.Second,
		CircuitBreaker: circuitbreaker.New("metadata", circuitbreaker.Config{MaxFailures: 5, Timeout: 30 * time.Second}),
	})
	proxyHandler.RegisterService(proxy.ServiceConfig{
		Name: "upload", BaseURL: "http://localhost:3002", Timeout: 30 * time.Second,
		CircuitBreaker: circuitbreaker.New("upload", circuitbreaker.Config{MaxFailures: 3, Timeout: 60 * time.Second}),
	})
	proxyHandler.RegisterService(proxy.ServiceConfig{
		Name: "user", BaseURL: "http://localhost:3003", Timeout: 5 * time.Second,
		CircuitBreaker: circuitbreaker.New("user", circuitbreaker.Config{MaxFailures: 5, Timeout: 30 * time.Second}),
	})

	public := r.Group("/api/v1")
	public.POST("/auth/register", proxyHandler.Forward("user", "/api/v1"))
	public.POST("/auth/login", proxyHandler.Forward("user", "/api/v1"))

	protected := r.Group("/api/v1")
	protected.Use(middleware.JWTAuth(middleware.JWTConfig{
		Secret: cfg.JWT.Secret,
		SkipPaths: []string{"/api/v1/auth/register", "/api/v1/auth/login", "/health", "/ready", "/metrics"},
	}))
	protected.GET("/auth/me", proxyHandler.Forward("user", "/api/v1"))
	protected.GET("/videos", proxyHandler.Forward("metadata", "/api/v1"))
	protected.GET("/videos/:id", proxyHandler.Forward("metadata", "/api/v1"))
	protected.POST("/videos", proxyHandler.Forward("metadata", "/api/v1"))
	protected.POST("/upload/request", proxyHandler.Forward("upload", "/api/v1"))
	protected.POST("/upload/complete", proxyHandler.Forward("upload", "/api/v1"))
}

func startServer(cfg internalConfig.Config, log *logger.Logger, r *gin.Engine) {
	server := graceful.NewServer(":"+cfg.Server.Port, r, log.GetZapLogger())
	server.OnShutdown(func(ctx context.Context) error {
		log.Info("Flushing logger...")
		return log.Sync()
	})

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server failed", zap.Error(err))
	}
}
