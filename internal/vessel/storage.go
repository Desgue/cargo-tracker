package vessel

import (
	"context"
	"database/sql"
	"errors"

	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type Model struct {
	ID              uuid.UUID `db:"id"`
	Name            string    `db:"name"`
	Capacity        int       `db:"capacity"`
	CurrentLocation string    `db:"current_location"`
}

func (m *Model) ToVessel() Vessel {
	return Vessel{
		ID:              m.ID.String(),
		Name:            m.Name,
		Capacity:        m.Capacity,
		CurrentLocation: m.CurrentLocation,
	}
}

type PostgresStorage struct {
	db *sqlx.DB
}

func NewPostgresStorage(db *sqlx.DB) *PostgresStorage {
	return &PostgresStorage{db: db}
}

func (s *PostgresStorage) GetAll(ctx context.Context) ([]Vessel, error) {
	query := "SELECT id, name, capacity, current_location FROM vessels"
	var models []Model
	err := s.db.SelectContext(ctx, &models, query)
	if err != nil {
		log.Error().Ctx(ctx).Err(err).Msg("Failed to retrieve vessels from database")
		return nil, err
	}
	vessels := make([]Vessel, 0, len(models))
	for m := range models {
		vessels = append(vessels, models[m].ToVessel())
	}
	return vessels, nil
}

func (s *PostgresStorage) GetByID(ctx context.Context, id string) (*Vessel, error) {
	query := "SELECT id, name, capacity, current_location FROM vessels WHERE id=$1"
	var model Model
	err := s.db.GetContext(ctx, &model, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrVesselNotFound
		}
		log.Error().Ctx(ctx).Err(err).Str("id", id).Msg("Failed to retrieve vessel from database")
		return nil, err
	}
	vessel := model.ToVessel()
	return &vessel, nil
}

func (s *PostgresStorage) GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Vessel], error) {
	query := "SELECT id, name, capacity, current_location FROM vessels ORDER BY id LIMIT $1 OFFSET $2"

	var models []Model
	err := s.db.SelectContext(ctx, &models, query, params.Limit+1, params.Offset)
	if err != nil {
		log.Error().Ctx(ctx).Err(err).Msg("Failed to retrieve paginated vessels from database")
		return nil, err
	}

	hasNext := len(models) > params.Limit
	if hasNext {
		models = models[:params.Limit]
	}

	vessels := make([]Vessel, 0, len(models))
	for i := range models {
		vessels = append(vessels, models[i].ToVessel())
	}

	return &pagination.Result[Vessel]{
		Data: vessels,
		Pagination: pagination.Response{
			Limit:   params.Limit,
			Offset:  params.Offset,
			HasNext: hasNext,
		},
	}, nil
}

func (s *PostgresStorage) Create(ctx context.Context, vessel Vessel) (*Vessel, error) {
	query := `INSERT INTO vessels (name, capacity, current_location)
			  VALUES ($1, $2, $3) RETURNING id`
	var id uuid.UUID
	err := s.db.QueryRowContext(ctx, query, vessel.Name, vessel.Capacity, vessel.CurrentLocation).Scan(&id)
	if err != nil {
		log.Error().Ctx(ctx).Err(err).Msg("Failed to create vessel in database")
		return nil, err
	}
	vessel.ID = id.String()
	return &vessel, nil
}
