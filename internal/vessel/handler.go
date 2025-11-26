package vessel

import (
	"context"
	"errors"
	"net/http"

	"github.com/defermenot/cargo-tracker/internal/response"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

type IService interface {
	GetAll(ctx context.Context) ([]Vessel, error)
	GetByID(ctx context.Context, id string) (*Vessel, error)
}

type VesselResponse struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Capacity        int    `json:"capacity"`
	CurrentLocation string `json:"current_location"`
}

func toVesselResponse(v Vessel) VesselResponse {
	return VesselResponse{
		ID:              v.ID,
		Name:            v.Name,
		Capacity:        v.Capacity,
		CurrentLocation: v.CurrentLocation,
	}
}

func ListVessels(service IService, w http.ResponseWriter, r *http.Request) {
	vessels, err := service.GetAll(r.Context())
	if err != nil {
		log.Error().Err(err).Msg("Failed to get vessels from service")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}
	var vesselResponses []VesselResponse
	for _, v := range vessels {
		vesselResponses = append(vesselResponses, toVesselResponse(v))
	}
	response.JSON(w, http.StatusOK, vesselResponses)
}

func GetVessel(service IService, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	if _, err := uuid.Parse(id); err != nil {
		response.BadRequest(w, ErrInvalidVesselID.Error())
		return
	}

	vessel, err := service.GetByID(r.Context(), id)
	if errors.Is(err, ErrVesselNotFound) {
		response.NotFound(w, err.Error())
		return
	}
	if err != nil {
		log.Error().Err(err).Str("id", id).Msg("Failed to get vessel from service")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}
	response.JSON(w, http.StatusOK, VesselResponse(*vessel))
}
