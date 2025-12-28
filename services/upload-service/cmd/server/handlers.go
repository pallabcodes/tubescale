package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/tubescale/pkg/kafka"
	"github.com/tubescale/pkg/logger"
	internalConfig "github.com/tubescale/services/upload-service/internal/config"
	"go.uber.org/zap"
)

type VideoUploadedEvent struct {
	VideoID   uint   `json:"video_id"`
	ObjectKey string `json:"object_key"`
	Timestamp int64  `json:"timestamp"`
}

func setupRouter(log *logger.Logger, mc *minio.Client, producer *kafka.Producer, cfg internalConfig.Config) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"service": "upload-service", "status": "ok"})
	})

	ctx := context.Background()

	r.POST("/upload/request", func(c *gin.Context) {
		var req struct {
			Filename string `json:"filename" binding:"required"`
			VideoID  uint   `json:"video_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		objectKey := fmt.Sprintf("raw/%s/%s", uuid.New().String(), req.Filename)
		presignedURL, err := mc.PresignedPutObject(ctx, cfg.Minio.Bucket, objectKey, 15*time.Minute)
		if err != nil {
			log.Error("Presigned URL generation failed", zap.Error(err))
			c.JSON(500, gin.H{"error": "Failed to generate upload URL"})
			return
		}

		c.JSON(200, gin.H{"upload_url": presignedURL.String(), "object_key": objectKey, "expires_in": "15m"})
	})

	r.POST("/upload/complete", func(c *gin.Context) {
		var req struct {
			ObjectKey string `json:"object_key" binding:"required"`
			VideoID   uint   `json:"video_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		if _, err := mc.StatObject(ctx, cfg.Minio.Bucket, req.ObjectKey, minio.StatObjectOptions{}); err != nil {
			c.JSON(404, gin.H{"error": "Object not found"})
			return
		}

		event := VideoUploadedEvent{VideoID: req.VideoID, ObjectKey: req.ObjectKey, Timestamp: time.Now().Unix()}
		eventBytes, _ := json.Marshal(event)
		if err := producer.Publish(ctx, []byte(fmt.Sprintf("%d", req.VideoID)), eventBytes); err != nil {
			c.JSON(500, gin.H{"error": "Failed to queue processing"})
			return
		}

		publicURL := url.URL{Scheme: "http", Host: cfg.Minio.Endpoint, Path: fmt.Sprintf("/%s/%s", cfg.Minio.Bucket, req.ObjectKey)}
		c.JSON(200, gin.H{"status": "processing", "object_key": req.ObjectKey, "public_url": publicURL.String()})
	})

	return r
}
