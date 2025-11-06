package cargo

type Status string

const (
	StatusPending   Status = "Pending"
	StatusInTransit Status = "In Transit"
	StatusDelivered Status = "Delivered"
)

type Cargo struct {
	ID          int    `json:"id"`
	TrackingID  string `json:"tracking_id"`
	Description string `json:"description"`
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Status      Status `json:"status"`
	VesselID    *int   `json:"vessel_id,omitempty"`
}
