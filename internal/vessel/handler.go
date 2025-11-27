package vessel

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/defermenot/cargo-tracker/internal/response"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

type IService interface {
	GetAll(ctx context.Context) ([]Vessel, error)
	GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Vessel], error)
	GetByID(ctx context.Context, id string) (*Vessel, error)
	Create(ctx context.Context, vessel Vessel) (*Vessel, error)
}

type CreateVesselRequest struct {
	Name            string `json:"name"`
	Capacity        int    `json:"capacity"`
	CurrentLocation string `json:"current_location"`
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
	if pagination.HasPaginationParams(r) {
		params := pagination.ParseParams(r)
		result, err := service.GetAllPaginated(r.Context(), params)
		if err != nil {
			log.Error().Err(err).Msg("Failed to get paginated vessels from service")
			response.InternalError(w, http.StatusText(http.StatusInternalServerError))
			return
		}

		vesselResponses := make([]VesselResponse, 0, len(result.Data))
		for _, v := range result.Data {
			vesselResponses = append(vesselResponses, toVesselResponse(v))
		}

		response.JSON(w, http.StatusOK, pagination.Result[VesselResponse]{
			Data:       vesselResponses,
			Pagination: result.Pagination,
		})
		return
	}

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

func CreateVessel(service IService, w http.ResponseWriter, r *http.Request) {
	var req CreateVesselRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	vessel := Vessel{
		Name:            req.Name,
		Capacity:        req.Capacity,
		CurrentLocation: req.CurrentLocation,
	}

	created, err := service.Create(r.Context(), vessel)
	if err != nil {
		if errors.Is(err, ErrMissingName) || errors.Is(err, ErrInvalidCapacity) || errors.Is(err, ErrMissingLocation) {
			response.BadRequest(w, err.Error())
			return
		}
		log.Error().Err(err).Msg("Failed to create vessel")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}

	response.JSON(w, http.StatusCreated, toVesselResponse(*created))
}
