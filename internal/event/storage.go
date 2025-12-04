package event

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type Storage interface {
	Save(ctx context.Context, event CargoStatusChanged) error
}

type PostgresStorage struct {
	db *sqlx.DB
}

func NewPostgresStorage(db *sqlx.DB) *PostgresStorage {
	return &PostgresStorage{db: db}
}

func (s *PostgresStorage) Save(ctx context.Context, event CargoStatusChanged) error {
	query := `
		INSERT INTO cargo_events (id, cargo_id, old_status, new_status, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`

	id := uuid.New().String()
	_, err := s.db.ExecContext(ctx, query, id, event.CargoID, event.OldStatus, event.NewStatus, event.Timestamp)
	if err != nil {
		log.Error().Ctx(ctx).Err(err).
			Int("cargo_id", event.CargoID).
			Str("old_status", event.OldStatus).
			Str("new_status", event.NewStatus).
			Msg("Failed to save cargo event")
		return err
	}

	log.Info().Ctx(ctx).
		Int("cargo_id", event.CargoID).
		Str("old_status", event.OldStatus).
		Str("new_status", event.NewStatus).
		Msg("Cargo event saved")

	return nil
}
