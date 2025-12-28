package model

import (
	"time"

	"gorm.io/gorm"
)

type VideoStatus string

const (
	StatusPending    VideoStatus = "PENDING"
	StatusProcessing VideoStatus = "PROCESSING"
	StatusReady      VideoStatus = "READY"
	StatusFailed     VideoStatus = "FAILED"
)

type User struct {
	ID        uint           `gorm:"primaryKey"`
	Email     string         `gorm:"uniqueIndex;not null"`
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type Video struct {
	ID          uint        `gorm:"primaryKey"`
	Title       string      `gorm:"not null"`
	Description string
	UserID      uint        `gorm:"index"`
	Status      VideoStatus `gorm:"default:PENDING"`
	SourceURL   string      // S3 URL of original file
	HLSURL      string      // S3 URL of master playlist
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
