package vessel

import "errors"

var (
	ErrVesselNotFound  = errors.New("vessel not found")
	ErrInvalidVesselID = errors.New("invalid vessel id")
)
