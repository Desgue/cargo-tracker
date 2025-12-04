package cargo

import (
	"context"

	"github.com/defermenot/cargo-tracker/internal/event"
	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/rs/zerolog/log"
)

type Service struct {
	storage        Storage
	eventPublisher event.Publisher
}

func NewService(storage Storage, eventPublisher event.Publisher) *Service {
	return &Service{
		storage:        storage,
		eventPublisher: eventPublisher,
	}
}

func (s *Service) GetAll(ctx context.Context) ([]Cargo, error) {
	cargos, err := s.storage.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return cargos, nil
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

func (s *Service) GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Cargo], error) {
	return s.storage.GetAllPaginated(ctx, params)
}

func (s *Service) UpdateStatus(ctx context.Context, id int, status Status) (*Cargo, error) {
	oldCargo, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	updatedCargo, err := s.storage.UpdateStatus(ctx, id, status)
	if err != nil {
		return nil, err
	}

	if err := s.eventPublisher.PublishCargoStatusChanged(ctx, id, string(oldCargo.Status), string(status)); err != nil {
		log.Error().Ctx(ctx).Err(err).
			Int("cargo_id", id).
			Str("old_status", string(oldCargo.Status)).
			Str("new_status", string(status)).
			Msg("Failed to publish cargo status changed event")
	}

	return updatedCargo, nil
}
