package tracking

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type Storage interface {
	Create(ctx context.Context, tracking Tracking) (*Tracking, error)
	GetAll(ctx context.Context) ([]Tracking, error)
	GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Tracking], error)
	GetByID(ctx context.Context, id string) (*Tracking, error)
	GetByCargoID(ctx context.Context, cargoID int) ([]Tracking, error)
	GetByCargoIDPaginated(ctx context.Context, cargoID int, params pagination.Params) (*pagination.Result[Tracking], error)
}

type Model struct {
	ID        uuid.UUID `db:"id"`
	CargoID   int       `db:"cargo_id"`
	Location  string    `db:"location"`
	Status    string    `db:"status"`
	Timestamp time.Time `db:"timestamp"`
}

func (m *Model) ToTracking() Tracking {
	return Tracking{
		ID:        m.ID.String(),
		CargoID:   m.CargoID,
		Location:  m.Location,
		Status:    Status(m.Status),
		Timestamp: m.Timestamp,
	}
}

type PostgresStorage struct {
	db *sqlx.DB
}

func NewPostgresStorage(db *sqlx.DB) *PostgresStorage {
	return &PostgresStorage{db: db}
}

func (s *PostgresStorage) Create(ctx context.Context, tracking Tracking) (*Tracking, error) {
	if tracking.CargoID == 0 {
		return nil, ErrMissingCargoID
	}
	if tracking.Location == "" {
		return nil, ErrMissingLocation
	}
	if !IsValidStatus(tracking.Status) {
		return nil, ErrInvalidStatus
	}

	query := `INSERT INTO trackings (cargo_id, location, status, timestamp)
			  VALUES ($1, $2, $3, $4) RETURNING id`
	var id uuid.UUID
	err := s.db.QueryRowContext(ctx, query, tracking.CargoID, tracking.Location, tracking.Status, tracking.Timestamp).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "foreign key constraint") && strings.Contains(err.Error(), "cargo_id") {
			return nil, ErrCargoNotFound
		}
		log.Error().Ctx(ctx).Err(err).Msg("Failed to create tracking in database")
		return nil, err
	}
	tracking.ID = id.String()
	return &tracking, nil
}

func (s *PostgresStorage) GetAll(ctx context.Context) ([]Tracking, error) {
	query := "SELECT id, cargo_id, location, status, timestamp FROM trackings ORDER BY timestamp DESC"
	var models []Model
	err := s.db.SelectContext(ctx, &models, query)
	if err != nil {
		log.Error().Ctx(ctx).Err(err).Msg("Failed to retrieve trackings from database")
		return nil, err
	}
	trackings := make([]Tracking, 0, len(models))
	for m := range models {
		trackings = append(trackings, models[m].ToTracking())
	}
	return trackings, nil
}

func (s *PostgresStorage) GetByID(ctx context.Context, id string) (*Tracking, error) {
	query := "SELECT id, cargo_id, location, status, timestamp FROM trackings WHERE id=$1"
	var model Model
	err := s.db.GetContext(ctx, &model, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTrackingNotFound
		}
		log.Error().Ctx(ctx).Err(err).Str("id", id).Msg("Failed to retrieve tracking from database")
		return nil, err
	}
	tracking := model.ToTracking()
	return &tracking, nil
}

func (s *PostgresStorage) GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Tracking], error) {
	query := "SELECT id, cargo_id, location, status, timestamp FROM trackings ORDER BY timestamp DESC LIMIT $1 OFFSET $2"

	var models []Model
	err := s.db.SelectContext(ctx, &models, query, params.Limit+1, params.Offset)
	if err != nil {
		log.Error().Ctx(ctx).Err(err).Msg("Failed to retrieve paginated trackings from database")
		return nil, err
	}

	hasNext := len(models) > params.Limit
	if hasNext {
		models = models[:params.Limit]
	}

	trackings := make([]Tracking, 0, len(models))
	for i := range models {
		trackings = append(trackings, models[i].ToTracking())
	}

	return &pagination.Result[Tracking]{
		Data: trackings,
		Pagination: pagination.Response{
			Limit:   params.Limit,
			Offset:  params.Offset,
			HasNext: hasNext,
		},
	}, nil
}

func (s *PostgresStorage) GetByCargoID(ctx context.Context, cargoID int) ([]Tracking, error) {
	query := "SELECT id, cargo_id, location, status, timestamp FROM trackings WHERE cargo_id=$1 ORDER BY timestamp DESC"
	var models []Model
	err := s.db.SelectContext(ctx, &models, query, cargoID)
	if err != nil {
		log.Error().Ctx(ctx).Err(err).Int("cargo_id", cargoID).Msg("Failed to retrieve trackings by cargo ID")
		return nil, err
	}
	trackings := make([]Tracking, 0, len(models))
	for m := range models {
		trackings = append(trackings, models[m].ToTracking())
	}
	return trackings, nil
}

func (s *PostgresStorage) GetByCargoIDPaginated(ctx context.Context, cargoID int, params pagination.Params) (*pagination.Result[Tracking], error) {
	query := "SELECT id, cargo_id, location, status, timestamp FROM trackings WHERE cargo_id=$1 ORDER BY timestamp DESC LIMIT $2 OFFSET $3"

	var models []Model
	err := s.db.SelectContext(ctx, &models, query, cargoID, params.Limit+1, params.Offset)
	if err != nil {
		log.Error().Ctx(ctx).Err(err).Int("cargo_id", cargoID).Msg("Failed to retrieve paginated trackings by cargo ID")
		return nil, err
	}

	hasNext := len(models) > params.Limit
	if hasNext {
		models = models[:params.Limit]
	}

	trackings := make([]Tracking, 0, len(models))
	for i := range models {
		trackings = append(trackings, models[i].ToTracking())
	}

	return &pagination.Result[Tracking]{
		Data: trackings,
		Pagination: pagination.Response{
			Limit:   params.Limit,
			Offset:  params.Offset,
			HasNext: hasNext,
		},
	}, nil
}
