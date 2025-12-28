package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	pkgConfig "github.com/tubescale/pkg/config"
	"github.com/tubescale/pkg/kafka"
	"github.com/tubescale/pkg/logger"
	internalConfig "github.com/tubescale/services/transcoder-service/internal/config"
	"go.uber.org/zap"
)

func main() {
	cfg, log := initService()
	defer log.Sync()

	minioClient := initMinio(cfg, log)
	consumer, producer := initKafka(cfg)
	defer consumer.Close()
	defer producer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	setupSignalHandler(cancel, log)
	runWorker(ctx, log, minioClient, consumer, producer, cfg.Minio.Bucket)
}

func initService() (internalConfig.Config, *logger.Logger) {
	var cfg internalConfig.Config
	configPath := "config"
	if os.Getenv("CONFIG_PATH") != "" {
		configPath = os.Getenv("CONFIG_PATH")
	}
	if err := pkgConfig.LoadConfig(configPath, "config", &cfg); err != nil {
		fmt.Printf("Config load failed: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.New(cfg.Logger)
	if err != nil {
		fmt.Printf("Logger init failed: %v\n", err)
		os.Exit(1)
	}
	log.Info("Transcoder Service starting")
	return cfg, log
}

func initMinio(cfg internalConfig.Config, log *logger.Logger) *minio.Client {
	client, err := minio.New(cfg.Minio.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.Minio.AccessKey, cfg.Minio.SecretKey, ""),
		Secure: cfg.Minio.UseSSL,
	})
	if err != nil {
		log.Fatal("MinIO connection failed", zap.Error(err))
	}
	return client
}

func initKafka(cfg internalConfig.Config) (*kafka.Consumer, *kafka.Producer) {
	consumer := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: cfg.Kafka.Brokers, Topic: cfg.Kafka.ConsumeTopic, GroupID: cfg.Kafka.GroupID,
	})
	producer := kafka.NewProducer(kafka.ProducerConfig{
		Brokers: cfg.Kafka.Brokers, Topic: cfg.Kafka.ProduceTopic,
	})
	return consumer, producer
}

func setupSignalHandler(cancel context.CancelFunc, log *logger.Logger) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		log.Info("Shutdown signal received")
		cancel()
	}()
}
