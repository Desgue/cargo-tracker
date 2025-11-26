package tracking

import "errors"

var (
	ErrTrackingNotFound  = errors.New("tracking entry not found")
	ErrInvalidTrackingID = errors.New("invalid tracking id")
	ErrCargoNotFound     = errors.New("cargo not found")
	ErrMissingCargoID    = errors.New("cargo id is required")
	ErrMissingLocation   = errors.New("location is required")
	ErrInvalidStatus     = errors.New("invalid status")
)
