package cargo

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type Storage interface {
	GetAll(ctx context.Context) ([]Cargo, error)
	GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Cargo], error)
	GetByID(ctx context.Context, id int) (*Cargo, error)
	Create(ctx context.Context, cargo Cargo) (*Cargo, error)
	UpdateStatus(ctx context.Context, id int, status Status) (*Cargo, error)
}

type Model struct {
	ID          int       `db:"id"`
	VesselID    uuid.UUID `db:"vessel_id"`
	Description string    `db:"description"`
	Origin      string    `db:"origin"`
	Destination string    `db:"destination"`
	Status      string    `db:"status"`
}

func (m *Model) ToCargo() Cargo {
	return Cargo{
		ID:          m.ID,
		VesselID:    m.VesselID.String(),
		Description: m.Description,
		Origin:      m.Origin,
		Destination: m.Destination,
		Status:      Status(m.Status),
	}
}

type PostgresStorage struct {
	db *sqlx.DB
}

func NewPostgresStorage(db *sqlx.DB) *PostgresStorage {
	return &PostgresStorage{db: db}
}

func (s *PostgresStorage) GetAll(ctx context.Context) ([]Cargo, error) {
	query := "SELECT id, vessel_id, description, origin, destination, status FROM cargos"
	var models []Model
	err := s.db.SelectContext(ctx, &models, query)
	if err != nil {
		log.Error().Ctx(ctx).Err(err).Msg("Failed to retrieve cargos from database")
		return nil, err
	}
	cargos := make([]Cargo, 0, len(models))
	for m := range models {
		cargos = append(cargos, models[m].ToCargo())
	}
	return cargos, nil
}

func (s *PostgresStorage) GetByID(ctx context.Context, id int) (*Cargo, error) {
	query := "SELECT id, vessel_id, description, origin, destination, status FROM cargos WHERE id=$1"
	var model Model
	err := s.db.GetContext(ctx, &model, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCargoNotFound
		}
		log.Error().Ctx(ctx).Err(err).Int("id", id).Msg("Failed to retrieve cargo from database")
		return nil, err
	}
	cargo := model.ToCargo()
	return &cargo, nil
}

func (s *PostgresStorage) Create(ctx context.Context, cargo Cargo) (*Cargo, error) {
	query := `INSERT INTO cargos (vessel_id, description, origin, destination, status)
			  VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var id int
	err := s.db.QueryRowContext(ctx, query, cargo.VesselID, cargo.Description, cargo.Origin, cargo.Destination, cargo.Status).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "foreign key constraint") && strings.Contains(err.Error(), "vessel_id") {
			return nil, ErrVesselNotFound
		}
		log.Error().Ctx(ctx).Err(err).Msg("Failed to create cargo in database")
		return nil, err
	}
	cargo.ID = id
	return &cargo, nil
}

func (s *PostgresStorage) GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Cargo], error) {
	query := "SELECT id, vessel_id, description, origin, destination, status FROM cargos ORDER BY id LIMIT $1 OFFSET $2"

	var models []Model
	err := s.db.SelectContext(ctx, &models, query, params.Limit+1, params.Offset)
	if err != nil {
		log.Error().Ctx(ctx).Err(err).Msg("Failed to retrieve paginated cargos from database")
		return nil, err
	}

	hasNext := len(models) > params.Limit
	if hasNext {
		models = models[:params.Limit]
	}

	cargos := make([]Cargo, 0, len(models))
	for i := range models {
		cargos = append(cargos, models[i].ToCargo())
	}

	return &pagination.Result[Cargo]{
		Data: cargos,
		Pagination: pagination.Response{
			Limit:   params.Limit,
			Offset:  params.Offset,
			HasNext: hasNext,
		},
	}, nil
}

func (s *PostgresStorage) UpdateStatus(ctx context.Context, id int, status Status) (*Cargo, error) {
	query := "UPDATE cargos SET status=$1, updated_at=NOW() WHERE id=$2"
	result, err := s.db.ExecContext(ctx, query, status, id)
	if err != nil {
		log.Error().Ctx(ctx).Err(err).Int("id", id).Msg("Failed to update cargo status")
		return nil, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, ErrCargoNotFound
	}
	return s.GetByID(ctx, id)
}
