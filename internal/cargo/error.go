package cargo

import "errors"

var (
	ErrCargoNotFound      = errors.New("cargo not found")
	ErrInvalidCargoID     = errors.New("invalid cargo id")
	ErrInvalidStatus      = errors.New("invalid status")
	ErrInvalidVesselID    = errors.New("invalid vessel id")
	ErrVesselNotFound     = errors.New("vessel not found")
	ErrMissingTrackingID  = errors.New("tracking id is required")
	ErrMissingOrigin      = errors.New("origin is required")
	ErrMissingDestination = errors.New("destination is required")
)
