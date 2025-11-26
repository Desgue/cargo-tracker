package vessel

type Vessel struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Capacity        int    `json:"capacity"`
	CurrentLocation string `json:"current_location"`
}
