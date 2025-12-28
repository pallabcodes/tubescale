package main

import (
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/tubescale/pkg/config"
	"github.com/tubescale/pkg/logger"
	internalConfig "github.com/tubescale/services/metadata-service/internal/config"
	"github.com/tubescale/services/metadata-service/internal/model"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Load Config
	var cfg internalConfig.Config
	var configPath = "config"
	if os.Getenv("CONFIG_PATH") != "" {
		configPath = os.Getenv("CONFIG_PATH")
	}
	if err := config.LoadConfig(configPath, "config", &cfg); err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 2. Logger
	log, err := logger.New(cfg.Logger)
	if err != nil {
		fmt.Printf("Initial logger failed: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	// 3. Database
	log.Info("Connecting to database", zap.String("dsn", cfg.Database.DSN))
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database", zap.Error(err))
	}

	// 4. Migration
	log.Info("Running auto-migrations...")
	if err := db.AutoMigrate(&model.User{}, &model.Video{}); err != nil {
		log.Fatal("Migration failed", zap.Error(err))
	}
	log.Info("Migration complete")

	// 5. HTTP Server
	r := gin.New()
	r.Use(gin.Recovery())
	
	r.GET("/health", func(c *gin.Context) {
		sqlDB, _ := db.DB()
		err := sqlDB.Ping()
		status := "ok"
		if err != nil {
			status = "db_down"
		}
		c.JSON(200, gin.H{
			"service": "metadata-service",
			"status": status,
		})
	})

	log.Info("Metadata Service starting", zap.String("port", cfg.Server.Port))
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Server start failed", zap.Error(err))
	}
}
