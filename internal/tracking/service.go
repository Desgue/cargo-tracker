package tracking

import (
	"fmt"
	"time"
)

type Service struct {
	trackings map[string]Tracking
	counter   int
}

func NewService() *Service {
	return &Service{
		trackings: map[string]Tracking{
			"1": {
				ID:        "1",
				CargoID:   "1",
				Location:  "Port of Rotterdam",
				Status:    StatusPending,
				Timestamp: time.Now().Add(-48 * time.Hour),
			},
			"2": {
				ID:        "2",
				CargoID:   "1",
				Location:  "Atlantic Ocean",
				Status:    StatusInTransit,
				Timestamp: time.Now().Add(-24 * time.Hour),
			},
		},
		counter: 2,
	}
}

func (s *Service) Create(tracking Tracking) (*Tracking, error) {
	if tracking.CargoID == "" {
		return nil, ErrMissingCargoID
	}
	if tracking.Location == "" {
		return nil, ErrMissingLocation
	}
	if !IsValidStatus(tracking.Status) {
		return nil, ErrInvalidStatus
	}

	s.counter++
	tracking.ID = fmt.Sprintf("%d", s.counter)

	s.trackings[tracking.ID] = tracking
	return &tracking, nil
}

func (s *Service) GetAll() ([]Tracking, error) {
	result := make([]Tracking, 0, len(s.trackings))
	for _, tracking := range s.trackings {
		result = append(result, tracking)
	}
	return result, nil
}

func (s *Service) GetByID(id string) (*Tracking, error) {
	tracking, ok := s.trackings[id]
	if !ok {
		return nil, ErrTrackingNotFound
	}
	return &tracking, nil
}

func (s *Service) GetByCargoID(cargoID string) ([]Tracking, error) {
	result := make([]Tracking, 0)
	for _, tracking := range s.trackings {
		if tracking.CargoID == cargoID {
			result = append(result, tracking)
		}
	}
	return result, nil
}
