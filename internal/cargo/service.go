package cargo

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

func (s *Service) GetAll(ctx context.Context, params pagination.Params) (*pagination.Result[Cargo], error) {
	return s.storage.GetAll(ctx, params)
}

func (s *Service) GetByID(ctx context.Context, id int) (*Cargo, error) {
	cargo, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return cargo, nil
}

func (s *Service) Create(ctx context.Context, cargo Cargo) (*Cargo, error) {
	return s.storage.Create(ctx, cargo)
}

func (s *Service) UpdateStatus(ctx context.Context, id int, status Status) (*Cargo, error) {
	return s.storage.UpdateStatus(ctx, id, status)
}
