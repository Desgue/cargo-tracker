package event

import (
	"context"
	"encoding/json"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/rs/zerolog/log"
)

type Consumer struct {
	subscriber message.Subscriber
	storage    Storage
	logger     watermill.LoggerAdapter
}

func NewConsumer(subscriber message.Subscriber, storage Storage, logger watermill.LoggerAdapter) *Consumer {
	return &Consumer{
		subscriber: subscriber,
		storage:    storage,
		logger:     logger,
	}
}

func (c *Consumer) Start(ctx context.Context) error {
	messages, err := c.subscriber.Subscribe(ctx, TopicCargoStatusChanged)
	if err != nil {
		c.logger.Error("Failed to subscribe to topic", err, watermill.LogFields{
			"topic": TopicCargoStatusChanged,
		})
		return err
	}

	c.logger.Info("Event consumer started", watermill.LogFields{
		"topic": TopicCargoStatusChanged,
	})

	go func() {
		for msg := range messages {
			if err := c.processMessage(ctx, msg); err != nil {
				c.logger.Error("Failed to process message", err, watermill.LogFields{
					"message_uuid": msg.UUID,
				})
				msg.Nack()
				continue
			}
			msg.Ack()
		}
	}()

	return nil
}

func (c *Consumer) processMessage(ctx context.Context, msg *message.Message) error {
	var event CargoStatusChanged
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		log.Error().Ctx(ctx).Err(err).Str("payload", string(msg.Payload)).Msg("Failed to unmarshal event")
		return err
	}

	log.Info().Ctx(ctx).
		Int("cargo_id", event.CargoID).
		Str("old_status", event.OldStatus).
		Str("new_status", event.NewStatus).
		Time("timestamp", event.Timestamp).
		Msg("Processing cargo status changed event")

	if err := c.storage.Save(ctx, event); err != nil {
		return err
	}

	return nil
}

func (c *Consumer) Close() error {
	return c.subscriber.Close()
}
