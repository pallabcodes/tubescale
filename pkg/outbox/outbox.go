package outbox

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// Event represents an outbox event
type Event struct {
	ID          uint           `gorm:"primaryKey"`
	AggregateID string         `gorm:"index"`
	EventType   string         `gorm:"index"`
	Payload     []byte         `gorm:"type:jsonb"`
	Status      string         `gorm:"index;default:pending"` // pending, published, failed
	CreatedAt   time.Time
	PublishedAt *time.Time
	Retries     int `gorm:"default:0"`
}

// Repository handles outbox persistence
type Repository struct {
	db *gorm.DB
}

// NewRepository creates an outbox repository
func NewRepository(db *gorm.DB) *Repository {
	db.AutoMigrate(&Event{})
	return &Repository{db: db}
}

// Store saves an event to the outbox (within existing transaction)
func (r *Repository) Store(tx *gorm.DB, aggregateID, eventType string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	event := &Event{
		AggregateID: aggregateID,
		EventType:   eventType,
		Payload:     data,
		Status:      "pending",
		CreatedAt:   time.Now(),
	}

	return tx.Create(event).Error
}

// GetPending returns pending events for publishing
func (r *Repository) GetPending(ctx context.Context, limit int) ([]Event, error) {
	var events []Event
	err := r.db.WithContext(ctx).
		Where("status = ?", "pending").
		Order("created_at ASC").
		Limit(limit).
		Find(&events).Error
	return events, err
}

// MarkPublished marks an event as published
func (r *Repository) MarkPublished(ctx context.Context, id uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&Event{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       "published",
			"published_at": &now,
		}).Error
}

// MarkFailed marks an event as failed and increments retry
func (r *Repository) MarkFailed(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).
		Model(&Event{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":  "failed",
			"retries": gorm.Expr("retries + 1"),
		}).Error
}
