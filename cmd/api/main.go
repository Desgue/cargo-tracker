package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/defermenot/cargo-tracker/internal/cargo"
	"github.com/defermenot/cargo-tracker/internal/cfg"
	"github.com/defermenot/cargo-tracker/internal/database"
	"github.com/defermenot/cargo-tracker/internal/event"
	"github.com/defermenot/cargo-tracker/internal/server"
	"github.com/defermenot/cargo-tracker/internal/tracking"
	"github.com/defermenot/cargo-tracker/internal/vessel"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg := cfg.LoadConfig()
	db, err := database.ConnectPostgres(cfg.DatabaseDSN)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to the database")
	}
	defer db.Close()

	watermillLogger := watermill.NewStdLogger(false, false)
	brokers := strings.Split(cfg.KafkaBrokers, ",")

	publisher, err := kafka.NewPublisher(
		kafka.PublisherConfig{
			Brokers:   brokers,
			Marshaler: kafka.DefaultMarshaler{},
		},
		watermillLogger,
	)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create Kafka publisher")
	}
	defer publisher.Close()

	subscriber, err := kafka.NewSubscriber(
		kafka.SubscriberConfig{
			Brokers:       brokers,
			Unmarshaler:   kafka.DefaultMarshaler{},
			ConsumerGroup: cfg.KafkaConsumerGroup,
		},
		watermillLogger,
	)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create Kafka subscriber")
	}
	defer subscriber.Close()

	eventPublisher := event.NewKafkaPublisher(publisher, watermillLogger)
	eventStorage := event.NewPostgresStorage(db)
	eventConsumer := event.NewConsumer(subscriber, eventStorage, watermillLogger)

	ctx := context.Background()
	if err := eventConsumer.Start(ctx); err != nil {
		log.Fatal().Err(err).Msg("Failed to start event consumer")
	}
	log.Info().Msg("Event consumer started")

	vesselStore := vessel.NewPostgresStorage(db)
	vesselService := vessel.NewService(vesselStore)

	cargoStore := cargo.NewPostgresStorage(db)
	cargoService := cargo.NewService(cargoStore, eventPublisher)

	trackingStore := tracking.NewPostgresStorage(db)
	trackingService := tracking.NewService(trackingStore)

	srv := server.New("8080", vesselService, cargoService, trackingService)

	go func() {
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server failed to start")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Received shutdown signal")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	if err := eventConsumer.Close(); err != nil {
		log.Error().Err(err).Msg("Failed to close event consumer")
	}

	if err := eventPublisher.Close(); err != nil {
		log.Error().Err(err).Msg("Failed to close event publisher")
	}

	log.Info().Msg("Server exited gracefully")
}
