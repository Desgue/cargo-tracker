package vessel

import (
	"context"

	"github.com/defermenot/cargo-tracker/internal/pagination"
)

type Storage interface {
	GetAll(ctx context.Context) ([]Vessel, error)
	GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Vessel], error)
	GetByID(ctx context.Context, id string) (*Vessel, error)
	Create(ctx context.Context, vessel Vessel) (*Vessel, error)
}
type Service struct {
	storage Storage
}

func NewService(storage Storage) *Service {
	return &Service{
		storage: storage,
	}
}

func (s *Service) GetAll(ctx context.Context) ([]Vessel, error) {
	vessels, err := s.storage.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return vessels, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*Vessel, error) {
	vessel, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return vessel, nil
}

func (s *Service) GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Vessel], error) {
	return s.storage.GetAllPaginated(ctx, params)
}

func (s *Service) Create(ctx context.Context, vessel Vessel) (*Vessel, error) {
	if vessel.Name == "" {
		return nil, ErrMissingName
	}
	if vessel.Capacity <= 0 {
		return nil, ErrInvalidCapacity
	}
	if vessel.CurrentLocation == "" {
		return nil, ErrMissingLocation
	}
	return s.storage.Create(ctx, vessel)
}
