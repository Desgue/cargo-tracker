package tracking

import "time"

type Tracking struct {
	ID        string    `json:"id"`
	CargoID   string    `json:"cargo_id"`
	Location  string    `json:"location"`
	Status    Status    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

type Status string

const (
	StatusPending   Status = "pending"
	StatusInTransit Status = "in_transit"
	StatusDelivered Status = "delivered"
)

func IsValidStatus(status Status) bool {
	switch status {
	case StatusPending, StatusInTransit, StatusDelivered:
		return true
	default:
		return false
	}
}
