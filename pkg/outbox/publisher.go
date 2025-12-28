package outbox

import (
	"context"
	"encoding/json"
	"time"

	"github.com/tubescale/pkg/kafka"
	"go.uber.org/zap"
)

// Publisher polls outbox and publishes to Kafka
type Publisher struct {
	repo     *Repository
	producer *kafka.Producer
	logger   *zap.Logger
	interval time.Duration
	batchSize int
}

// NewPublisher creates an outbox publisher
func NewPublisher(repo *Repository, producer *kafka.Producer, logger *zap.Logger) *Publisher {
	return &Publisher{
		repo:     repo,
		producer: producer,
		logger:   logger,
		interval: 1 * time.Second,
		batchSize: 100,
	}
}

// Start begins the polling loop
func (p *Publisher) Start(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("Outbox publisher shutting down")
			return
		case <-ticker.C:
			p.publishBatch(ctx)
		}
	}
}

func (p *Publisher) publishBatch(ctx context.Context) {
	events, err := p.repo.GetPending(ctx, p.batchSize)
	if err != nil {
		p.logger.Error("Failed to get pending events", zap.Error(err))
		return
	}

	for _, event := range events {
		if err := p.publishEvent(ctx, event); err != nil {
			p.logger.Error("Failed to publish event",
				zap.Uint("id", event.ID),
				zap.String("type", event.EventType),
				zap.Error(err),
			)
			p.repo.MarkFailed(ctx, event.ID)
		} else {
			p.repo.MarkPublished(ctx, event.ID)
		}
	}
}

func (p *Publisher) publishEvent(ctx context.Context, event Event) error {
	return p.producer.Publish(ctx, []byte(event.AggregateID), event.Payload)
}

// ParsePayload unmarshals event payload
func ParsePayload[T any](event Event) (T, error) {
	var result T
	err := json.Unmarshal(event.Payload, &result)
	return result, err
}
