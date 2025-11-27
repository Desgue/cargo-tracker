package tracking

import (
	"context"

	"github.com/defermenot/cargo-tracker/internal/pagination"
)

type Service struct {
	storage Storage
}

func NewService(storage Storage) *Service {
	return &Service{
		storage: storage,
	}
}

func (s *Service) Create(ctx context.Context, tracking Tracking) (*Tracking, error) {
	return s.storage.Create(ctx, tracking)
}

func (s *Service) GetAll(ctx context.Context) ([]Tracking, error) {
	trackings, err := s.storage.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return trackings, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*Tracking, error) {
	tracking, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return tracking, nil
}

func (s *Service) GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Tracking], error) {
	return s.storage.GetAllPaginated(ctx, params)
}

func (s *Service) GetByCargoID(ctx context.Context, cargoID int) ([]Tracking, error) {
	trackings, err := s.storage.GetByCargoID(ctx, cargoID)
	if err != nil {
		return nil, err
	}
	return trackings, nil
}

func (s *Service) GetByCargoIDPaginated(ctx context.Context, cargoID int, params pagination.Params) (*pagination.Result[Tracking], error) {
	return s.storage.GetByCargoIDPaginated(ctx, cargoID, params)
}
