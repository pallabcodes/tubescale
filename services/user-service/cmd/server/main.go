package main

import (
	"fmt"
	"os"

	"github.com/tubescale/pkg/config"
	"github.com/tubescale/pkg/logger"
	internalConfig "github.com/tubescale/services/user-service/internal/config"
	"go.uber.org/zap"
)

func main() {
	cfg, log := initService()
	defer log.Sync()

	r := setupRouter(cfg, log)

	log.Info("User Service starting", zap.String("port", cfg.Server.Port))
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Server failed", zap.Error(err))
	}
}

func initService() (internalConfig.Config, *logger.Logger) {
	var cfg internalConfig.Config
	configPath := "config"
	if os.Getenv("CONFIG_PATH") != "" {
		configPath = os.Getenv("CONFIG_PATH")
	}
	if err := config.LoadConfig(configPath, "config", &cfg); err != nil {
		fmt.Printf("Config load failed: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.New(cfg.Logger)
	if err != nil {
		fmt.Printf("Logger init failed: %v\n", err)
		os.Exit(1)
	}
	return cfg, log
}
