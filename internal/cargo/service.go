package cargo

type Service struct {
	cargos map[int]Cargo
}

func NewService() *Service {
	vesselID1 := 1
	vesselID2 := 2
	return &Service{
		cargos: map[int]Cargo{
			1: {ID: 1, TrackingID: "CRG001", Description: "Electronics", Origin: "Shanghai", Destination: "Rotterdam", Status: StatusInTransit, VesselID: &vesselID1},
			2: {ID: 2, TrackingID: "CRG002", Description: "Furniture", Origin: "Singapore", Destination: "Los Angeles", Status: StatusPending, VesselID: &vesselID2},
		},
	}
}

func (s *Service) GetAll() ([]Cargo, error) {
	cargos := make([]Cargo, 0, len(s.cargos))
	for _, c := range s.cargos {
		cargos = append(cargos, c)
	}
	return cargos, nil
}

func (s *Service) GetByID(id int) (*Cargo, error) {
	cargo, ok := s.cargos[id]
	if !ok {
		return nil, ErrCargoNotFound
	}
	return &cargo, nil
}

func (s *Service) Create(cargo Cargo) (*Cargo, error) {
	s.cargos[cargo.ID] = cargo
	return &cargo, nil
}

func (s *Service) UpdateStatus(id int, status Status) (*Cargo, error) {
	cargo, ok := s.cargos[id]
	if !ok {
		return nil, ErrCargoNotFound
	}
	cargo.Status = status
	s.cargos[id] = cargo
	return &cargo, nil
}
