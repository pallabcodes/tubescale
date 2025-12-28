package main

import (
	"fmt"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/tubescale/pkg/config"
	"github.com/tubescale/pkg/logger"
	"github.com/tubescale/pkg/middleware"
	"github.com/tubescale/pkg/ratelimit"
	internalConfig "github.com/tubescale/services/api-gateway/internal/config"
	"go.uber.org/zap"
)

func main() {
	cfg, log := initService()
	defer log.Sync()

	r := setupRouter(cfg, log)
	startServer(cfg, log, r)
}

func initService() (internalConfig.Config, *logger.Logger) {
	var cfg internalConfig.Config
	configPath := "config"
	if os.Getenv("CONFIG_PATH") != "" {
		configPath = os.Getenv("CONFIG_PATH")
	}

	if err := config.LoadConfig(configPath, "config", &cfg); err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.New(cfg.Logger)
	if err != nil {
		fmt.Printf("Failed to init logger: %v\n", err)
		os.Exit(1)
	}

	log.Info("Starting API Gateway", zap.String("port", cfg.Server.Port))
	return cfg, log
}

func setupRouter(cfg internalConfig.Config, log *logger.Logger) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.CorrelationID())
	r.Use(middleware.Recovery(log.GetZapLogger()))
	r.Use(middleware.RequestLogger(log.GetZapLogger()))
	r.Use(middleware.Prometheus())

	limiter := ratelimit.NewInMemoryLimiter(ratelimit.TokenBucketConfig{
		Rate: 10, Interval: time.Second, Burst: 20,
	})
	r.Use(middleware.RateLimit(middleware.RateLimitConfig{Limiter: limiter}))

	r.GET("/health", healthHandler)
	r.GET("/ready", readyHandler)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	setupRoutes(r, cfg, log)
	return r
}

func healthHandler(c *gin.Context) {
	c.JSON(200, gin.H{"status": "ok", "service": "api-gateway", "time": time.Now().UTC().Format(time.RFC3339)})
}

func readyHandler(c *gin.Context) {
	c.JSON(200, gin.H{"ready": true})
}
