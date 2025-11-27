package cargo

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/defermenot/cargo-tracker/internal/response"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

type IService interface {
	Create(ctx context.Context, cargo Cargo) (*Cargo, error)
	GetAll(ctx context.Context) ([]Cargo, error)
	GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Cargo], error)
	GetByID(ctx context.Context, id int) (*Cargo, error)
	UpdateStatus(ctx context.Context, id int, status Status) (*Cargo, error)
}

type CreateCargoRequest struct {
	TrackingID  string `json:"tracking_id"`
	Description string `json:"description"`
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	VesselID    string `json:"vessel_id"`
}

type cargoResponse struct {
	ID          int    `json:"id"`
	TrackingID  string `json:"tracking_id"`
	Description string `json:"description"`
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Status      Status `json:"status"`
	VesselID    string `json:"vessel_id"`
}

func CargoResponse(c Cargo) cargoResponse {
	return cargoResponse{
		ID:          c.ID,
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

func CreateCargo(service IService, w http.ResponseWriter, r *http.Request) {
	var req CreateCargoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	cargo := Cargo{
		Description: req.Description,
		Origin:      req.Origin,
		Destination: req.Destination,
		VesselID:    req.VesselID,
	}

	created, err := service.Create(r.Context(), cargo)
	if err != nil {
		if errors.Is(err, ErrMissingTrackingID) || errors.Is(err, ErrMissingOrigin) ||
		   errors.Is(err, ErrMissingDestination) || errors.Is(err, ErrVesselNotFound) {
			response.BadRequest(w, err.Error())
			return
		}
		log.Error().Err(err).Msg("Failed to create cargo")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}

	response.JSON(w, http.StatusCreated, CargoResponse(*created))
}

func ListCargos(service IService, w http.ResponseWriter, r *http.Request) {
	if pagination.HasPaginationParams(r) {
		params := pagination.ParseParams(r)
		result, err := service.GetAllPaginated(r.Context(), params)
		if err != nil {
			log.Error().Err(err).Msg("Failed to get paginated cargos from service")
			response.InternalError(w, http.StatusText(http.StatusInternalServerError))
			return
		}

		cargoResponses := make([]cargoResponse, 0, len(result.Data))
		for _, cargo := range result.Data {
			cargoResponses = append(cargoResponses, CargoResponse(cargo))
		}

		response.JSON(w, http.StatusOK, pagination.Result[cargoResponse]{
			Data:       cargoResponses,
			Pagination: result.Pagination,
		})
		return
	}

	cargos, err := service.GetAll(r.Context())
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

func GetCargo(service IService, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.BadRequest(w, ErrInvalidCargoID.Error())
		return
	}

	cargo, err := service.GetByID(r.Context(), id)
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

func UpdateCargoStatus(service IService, w http.ResponseWriter, r *http.Request) {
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

	cargo, err := service.UpdateStatus(r.Context(), id, req.Status)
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
