package event

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
)

const TopicCargoStatusChanged = "cargo.status.changed"

type Publisher interface {
	PublishCargoStatusChanged(ctx context.Context, cargoID int, oldStatus, newStatus string) error
	Close() error
}

type KafkaPublisher struct {
	publisher message.Publisher
	logger    watermill.LoggerAdapter
}

func NewKafkaPublisher(publisher message.Publisher, logger watermill.LoggerAdapter) *KafkaPublisher {
	return &KafkaPublisher{
		publisher: publisher,
		logger:    logger,
	}
}

func (p *KafkaPublisher) PublishCargoStatusChanged(ctx context.Context, cargoID int, oldStatus, newStatus string) error {
	event := CargoStatusChanged{
		CargoID:   cargoID,
		OldStatus: oldStatus,
		NewStatus: newStatus,
		Timestamp: time.Now(),
	}

	payload, err := json.Marshal(event)
	if err != nil {
		p.logger.Error("Failed to marshal event", err, nil)
		return err
	}

	msg := message.NewMessage(watermill.NewUUID(), payload)

	if err := p.publisher.Publish(TopicCargoStatusChanged, msg); err != nil {
		p.logger.Error("Failed to publish event", err, watermill.LogFields{
			"cargo_id":   cargoID,
			"old_status": oldStatus,
			"new_status": newStatus,
		})
		return err
	}

	p.logger.Debug("Event published", watermill.LogFields{
		"cargo_id":   cargoID,
		"old_status": oldStatus,
		"new_status": newStatus,
		"topic":      TopicCargoStatusChanged,
	})

	return nil
}

func (p *KafkaPublisher) Close() error {
	return p.publisher.Close()
}
