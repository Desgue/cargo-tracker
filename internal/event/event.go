package event

import "time"

type CargoStatusChanged struct {
	ID        string    `json:"id" db:"id"`
	CargoID   int       `json:"cargo_id" db:"cargo_id"`
	OldStatus string    `json:"old_status" db:"old_status"`
	NewStatus string    `json:"new_status" db:"new_status"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
