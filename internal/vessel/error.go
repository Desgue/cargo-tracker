package vessel

import "errors"

var (
	ErrVesselNotFound    = errors.New("vessel not found")
	ErrInvalidVesselID   = errors.New("invalid vessel id")
	ErrMissingName       = errors.New("vessel name is required")
	ErrInvalidCapacity   = errors.New("vessel capacity must be greater than 0")
	ErrMissingLocation   = errors.New("vessel current location is required")
)
