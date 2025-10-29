package vessel

type Service struct {
	vessels map[int]Vessel
}

func NewService() *Service {
	return &Service{
		vessels: map[int]Vessel{
			1: {ID: 1, Name: "Ocean Voyager", Capacity: 5000, CurrentLocation: "Port of Rotterdam"},
			2: {ID: 2, Name: "Sea Master", Capacity: 3000, CurrentLocation: "Port of Singapore"},
		},
	}
}

func (s *Service) GetAll() ([]Vessel, error) {
	vessels := make([]Vessel, 0, len(s.vessels))
	for _, v := range s.vessels {
		vessels = append(vessels, v)
	}
	return vessels, nil
}

func (s *Service) GetByID(id int) (*Vessel, error) {
	vessel, ok := s.vessels[id]
	if !ok {
		return nil, ErrVesselNotFound
	}
	return &vessel, nil
}
