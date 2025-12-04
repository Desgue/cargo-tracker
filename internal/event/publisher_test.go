package event

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	kafkaTC "github.com/testcontainers/testcontainers-go/modules/kafka"
)

func setupKafka(t *testing.T) ([]string, func()) {
	ctx := context.Background()

	kafkaContainer, err := kafkaTC.Run(ctx, "confluentinc/confluent-local:7.7.0")
	require.NoError(t, err)

	brokers, err := kafkaContainer.Brokers(ctx)
	require.NoError(t, err)

	cleanup := func() {
		_ = testcontainers.TerminateContainer(kafkaContainer)
	}

	return brokers, cleanup
}

func TestPublishCargoStatusChanged(t *testing.T) {
	brokers, cleanup := setupKafka(t)
	defer cleanup()

	logger := watermill.NewStdLogger(false, false)

	watermillPublisher, err := kafka.NewPublisher(
		kafka.PublisherConfig{
			Brokers:   brokers,
			Marshaler: kafka.DefaultMarshaler{},
		},
		logger,
	)
	require.NoError(t, err)
	defer watermillPublisher.Close()

	publisher := NewKafkaPublisher(watermillPublisher, logger)

	watermillSubscriber, err := kafka.NewSubscriber(
		kafka.SubscriberConfig{
			Brokers:       brokers,
			Unmarshaler:   kafka.DefaultMarshaler{},
			ConsumerGroup: "test-consumer",
		},
		logger,
	)
	require.NoError(t, err)
	defer watermillSubscriber.Close()

	messages, err := watermillSubscriber.Subscribe(context.Background(), TopicCargoStatusChanged)
	require.NoError(t, err)

	err = publisher.PublishCargoStatusChanged(context.Background(), 1, "Pending", "In Transit")
	require.NoError(t, err)

	select {
	case msg := <-messages:
		var event CargoStatusChanged
		err = json.Unmarshal(msg.Payload, &event)
		require.NoError(t, err)

		assert.Equal(t, 1, event.CargoID)
		assert.Equal(t, "Pending", event.OldStatus)
		assert.Equal(t, "In Transit", event.NewStatus)
		assert.NotZero(t, event.Timestamp)

		msg.Ack()
	case <-time.After(10 * time.Second):
		t.Fatal("Timeout waiting for message")
	}
}
