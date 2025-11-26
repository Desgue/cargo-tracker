package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/defermenot/cargo-tracker/internal/cargo"
	"github.com/defermenot/cargo-tracker/internal/cfg"
	"github.com/defermenot/cargo-tracker/internal/database"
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

	vesselStore := vessel.NewPostgresStorage(db)
	vesselService := vessel.NewService(vesselStore)

	cargoStore := cargo.NewPostgresStorage(db)
	cargoService := cargo.NewService(cargoStore)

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

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exited gracefully")
}
