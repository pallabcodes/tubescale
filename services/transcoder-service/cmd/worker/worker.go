package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/minio/minio-go/v7"
	"github.com/tubescale/pkg/kafka"
	"github.com/tubescale/pkg/logger"
	"go.uber.org/zap"
)

type VideoUploadedEvent struct {
	VideoID   uint   `json:"video_id"`
	ObjectKey string `json:"object_key"`
}

func runWorker(ctx context.Context, log *logger.Logger, mc *minio.Client, consumer *kafka.Consumer, producer *kafka.Producer, bucket string) {
	log.Info("Listening for events")
	for {
		select {
		case <-ctx.Done():
			log.Info("Worker shutting down")
			return
		default:
			msg, err := consumer.Consume(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Error("Consume error", zap.Error(err))
				continue
			}

			var event VideoUploadedEvent
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				log.Error("Event parse error", zap.Error(err))
				continue
			}

			log.Info("Processing video", zap.Uint("video_id", event.VideoID))
			if err := processVideo(ctx, log, mc, producer, bucket, event); err != nil {
				log.Error("Transcode failed", zap.Error(err))
				continue
			}
			log.Info("Transcode complete", zap.Uint("video_id", event.VideoID))
		}
	}
}

func processVideo(ctx context.Context, log *logger.Logger, mc *minio.Client, producer *kafka.Producer, bucket string, event VideoUploadedEvent) error {
	tmpDir, err := os.MkdirTemp("", "transcode-*")
	if err != nil {
		return fmt.Errorf("temp dir creation failed: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	srcPath := filepath.Join(tmpDir, "source.mp4")
	if err := mc.FGetObject(ctx, bucket, event.ObjectKey, srcPath, minio.GetObjectOptions{}); err != nil {
		return fmt.Errorf("download failed: %w", err)
	}

	hlsDir := filepath.Join(tmpDir, "hls")
	os.MkdirAll(hlsDir, 0755)

	cmd := exec.CommandContext(ctx, "ffmpeg", "-i", srcPath, "-codec:", "copy", "-start_number", "0", "-hls_time", "10", "-hls_list_size", "0", "-f", "hls", filepath.Join(hlsDir, "playlist.m3u8"))
	if output, err := cmd.CombinedOutput(); err != nil {
		log.Error("FFmpeg failed", zap.String("output", string(output)))
		return fmt.Errorf("ffmpeg failed: %w", err)
	}

	files, _ := filepath.Glob(filepath.Join(hlsDir, "*"))
	for _, f := range files {
		objectName := fmt.Sprintf("hls/%d/%s", event.VideoID, filepath.Base(f))
		if _, err := mc.FPutObject(ctx, bucket, objectName, f, minio.PutObjectOptions{}); err != nil {
			return fmt.Errorf("upload segment failed: %w", err)
		}
	}

	completionEvent := map[string]interface{}{"video_id": event.VideoID, "hls_path": fmt.Sprintf("hls/%d/playlist.m3u8", event.VideoID), "status": "TRANSCODED"}
	eventBytes, _ := json.Marshal(completionEvent)
	return producer.Publish(ctx, []byte(fmt.Sprintf("%d", event.VideoID)), eventBytes)
}
