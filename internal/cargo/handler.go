package cargo

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/defermenot/cargo-tracker/internal/response"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

type ICargoService interface {
	Create(cargo Cargo) (*Cargo, error)
	GetAll() ([]Cargo, error)
	GetByID(id int) (*Cargo, error)
	UpdateStatus(id int, status Status) (*Cargo, error)
}

type CreateCargoRequest struct {
	TrackingID  string `json:"tracking_id"`
	Description string `json:"description"`
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	VesselID    *int   `json:"vessel_id,omitempty"`
}

type cargoResponse struct {
	ID          int    `json:"id"`
	TrackingID  string `json:"tracking_id"`
	Description string `json:"description"`
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Status      Status `json:"status"`
	VesselID    *int   `json:"vessel_id,omitempty"`
}

func CargoResponse(c Cargo) cargoResponse {
	return cargoResponse{
		ID:          c.ID,
		TrackingID:  c.TrackingID,
		Description: c.Description,
		Origin:      c.Origin,
		Destination: c.Destination,
		Status:      c.Status,
		VesselID:    c.VesselID,
	}
}

type UpdateStatusRequest struct {
	Status Status `json:"status"`
}

func CreateCargo(service ICargoService, w http.ResponseWriter, r *http.Request) {
	var req CreateCargoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	cargo := Cargo{
		TrackingID:  req.TrackingID,
		Description: req.Description,
		Origin:      req.Origin,
		Destination: req.Destination,
		VesselID:    req.VesselID,
	}

	created, err := service.Create(cargo)
	if err != nil {
		if errors.Is(err, ErrMissingTrackingID) || errors.Is(err, ErrMissingOrigin) || errors.Is(err, ErrMissingDestination) {
			response.BadRequest(w, err.Error())
			return
		}
		log.Error().Err(err).Msg("Failed to create cargo")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}

	response.JSON(w, http.StatusCreated, CargoResponse(*created))
}

func ListCargos(service ICargoService, w http.ResponseWriter, r *http.Request) {
	cargos, err := service.GetAll()
	if err != nil {
		log.Error().Err(err).Msg("Failed to get cargos from service")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}
	var cargoResponses []cargoResponse
	for _, cargo := range cargos {
		cargoResponses = append(cargoResponses, CargoResponse(cargo))
	}
	response.JSON(w, http.StatusOK, cargoResponses)
}

func GetCargo(service ICargoService, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.BadRequest(w, ErrInvalidCargoID.Error())
		return
	}

	cargo, err := service.GetByID(id)
	if errors.Is(err, ErrCargoNotFound) {
		response.NotFound(w, err.Error())
		return
	}
	if err != nil {
		log.Error().Err(err).Int("id", id).Msg("Failed to get cargo from service")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}

	response.JSON(w, http.StatusOK, cargo)
}

func UpdateCargoStatus(service ICargoService, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.BadRequest(w, ErrInvalidCargoID.Error())
		return
	}

	var req UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	cargo, err := service.UpdateStatus(id, req.Status)
	if errors.Is(err, ErrCargoNotFound) {
		response.NotFound(w, err.Error())
		return
	}
	if errors.Is(err, ErrInvalidStatus) {
		response.BadRequest(w, err.Error())
		return
	}
	if err != nil {
		log.Error().Err(err).Int("id", id).Msg("Failed to update cargo status")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}

	response.JSON(w, http.StatusOK, cargo)
}
