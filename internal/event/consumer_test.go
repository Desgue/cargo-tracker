package event

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	kafkaTC "github.com/testcontainers/testcontainers-go/modules/kafka"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func setupKafkaAndDB(t *testing.T) ([]string, *sqlx.DB, func()) {
	ctx := context.Background()

	kafkaContainer, err := kafkaTC.Run(ctx, "confluentinc/confluent-local:7.7.0")
	require.NoError(t, err)

	brokers, err := kafkaContainer.Brokers(ctx)
	require.NoError(t, err)

	postgresContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithInitScripts(
			filepath.Join("testdata", "migration.sql"),
			filepath.Join("testdata", "seed.sql"),
		),
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2),
		),
	)
	require.NoError(t, err)

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := sqlx.Connect("postgres", connStr)
	require.NoError(t, err)

	cleanup := func() {
		_ = db.Close()
		_ = testcontainers.TerminateContainer(kafkaContainer)
		_ = testcontainers.TerminateContainer(postgresContainer)
	}

	return brokers, db, cleanup
}

func TestConsumer_ProcessMessage(t *testing.T) {
	brokers, db, cleanup := setupKafkaAndDB(t)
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

	storage := NewPostgresStorage(db)
	consumer := NewConsumer(watermillSubscriber, storage, logger)

	err = consumer.Start(context.Background())
	require.NoError(t, err)

	err = publisher.PublishCargoStatusChanged(context.Background(), 1, "Pending", "In Transit")
	require.NoError(t, err)

	time.Sleep(2 * time.Second)

	var saved CargoStatusChanged
	query := `SELECT id, cargo_id, old_status, new_status, timestamp, created_at FROM cargo_events WHERE cargo_id = $1 ORDER BY created_at DESC LIMIT 1`
	err = db.Get(&saved, query, 1)
	require.NoError(t, err)

	assert.Equal(t, 1, saved.CargoID)
	assert.Equal(t, "Pending", saved.OldStatus)
	assert.Equal(t, "In Transit", saved.NewStatus)
	assert.NotZero(t, saved.Timestamp)
	assert.NotZero(t, saved.CreatedAt)
}
