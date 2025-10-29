package vessel

type Vessel struct {
	ID              int    `json:"id"`
	Name            string `json:"name"`
	Capacity        int    `json:"capacity"`
	CurrentLocation string `json:"current_location"`
}
