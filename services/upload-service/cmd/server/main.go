package main

import (
	"context"
	"fmt"
	"os"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/tubescale/pkg/config"
	"github.com/tubescale/pkg/kafka"
	"github.com/tubescale/pkg/logger"
	internalConfig "github.com/tubescale/services/upload-service/internal/config"
	"go.uber.org/zap"
)

func main() {
	cfg, log := initService()
	defer log.Sync()

	minioClient := initMinio(cfg, log)
	producer := initKafka(cfg, log)
	defer producer.Close()

	r := setupRouter(log, minioClient, producer, cfg)

	log.Info("Upload Service starting", zap.String("port", cfg.Server.Port))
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
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.New(cfg.Logger)
	if err != nil {
		fmt.Printf("Logger init failed: %v\n", err)
		os.Exit(1)
	}
	return cfg, log
}

func initMinio(cfg internalConfig.Config, log *logger.Logger) *minio.Client {
	log.Info("Connecting to MinIO", zap.String("endpoint", cfg.Minio.Endpoint))
	client, err := minio.New(cfg.Minio.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.Minio.AccessKey, cfg.Minio.SecretKey, ""),
		Secure: cfg.Minio.UseSSL,
	})
	if err != nil {
		log.Fatal("MinIO connection failed", zap.Error(err))
	}

	ctx := context.Background()
	exists, err := client.BucketExists(ctx, cfg.Minio.Bucket)
	if err != nil {
		log.Fatal("Bucket check failed", zap.Error(err))
	}
	if !exists {
		log.Info("Creating bucket", zap.String("bucket", cfg.Minio.Bucket))
		if err := client.MakeBucket(ctx, cfg.Minio.Bucket, minio.MakeBucketOptions{}); err != nil {
			log.Fatal("Bucket creation failed", zap.Error(err))
		}
	}
	return client
}

func initKafka(cfg internalConfig.Config, log *logger.Logger) *kafka.Producer {
	log.Info("Connecting to Kafka", zap.Strings("brokers", cfg.Kafka.Brokers))
	return kafka.NewProducer(kafka.ProducerConfig{
		Brokers: cfg.Kafka.Brokers, Topic: cfg.Kafka.Topic,
	})
}
