package tracking

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/defermenot/cargo-tracker/internal/response"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

type IService interface {
	Create(ctx context.Context, tracking Tracking) (*Tracking, error)
	GetAll(ctx context.Context) ([]Tracking, error)
	GetAllPaginated(ctx context.Context, params pagination.Params) (*pagination.Result[Tracking], error)
	GetByID(ctx context.Context, id string) (*Tracking, error)
	GetByCargoID(ctx context.Context, cargoID int) ([]Tracking, error)
	GetByCargoIDPaginated(ctx context.Context, cargoID int, params pagination.Params) (*pagination.Result[Tracking], error)
}

type CreateTrackingRequest struct {
	CargoID   int       `json:"cargo_id"`
	Location  string    `json:"location"`
	Status    Status    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	VesselID  *string   `json:"vessel_id,omitempty"`
	Notes     string    `json:"notes,omitempty"`
}

type trackingResponse struct {
	ID        string    `json:"id"`
	CargoID   int       `json:"cargo_id"`
	Location  string    `json:"location"`
	Status    Status    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	VesselID  *string   `json:"vessel_id,omitempty"`
	Notes     string    `json:"notes,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func TrackingResponse(t Tracking) trackingResponse {
	return trackingResponse{
		ID:        t.ID,
		CargoID:   t.CargoID,
		Location:  t.Location,
		Status:    t.Status,
		Timestamp: t.Timestamp,
	}
}

func CreateTracking(service IService, w http.ResponseWriter, r *http.Request) {
	var req CreateTrackingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	tracking := Tracking{
		CargoID:   req.CargoID,
		Location:  req.Location,
		Status:    req.Status,
		Timestamp: req.Timestamp,
	}

	created, err := service.Create(r.Context(), tracking)
	if err != nil {
		if errors.Is(err, ErrMissingCargoID) || errors.Is(err, ErrMissingLocation) ||
			errors.Is(err, ErrInvalidStatus) || errors.Is(err, ErrCargoNotFound) {
			response.BadRequest(w, err.Error())
			return
		}
		log.Error().Err(err).Msg("Failed to create tracking entry")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}

	response.JSON(w, http.StatusCreated, TrackingResponse(*created))
}

func ListTracking(service IService, w http.ResponseWriter, r *http.Request) {
	if pagination.HasPaginationParams(r) {
		params := pagination.ParseParams(r)
		result, err := service.GetAllPaginated(r.Context(), params)
		if err != nil {
			log.Error().Err(err).Msg("Failed to list paginated tracking entries")
			response.InternalError(w, http.StatusText(http.StatusInternalServerError))
			return
		}

		trackingResponses := make([]trackingResponse, 0, len(result.Data))
		for _, tracking := range result.Data {
			trackingResponses = append(trackingResponses, TrackingResponse(tracking))
		}

		response.JSON(w, http.StatusOK, pagination.Result[trackingResponse]{
			Data:       trackingResponses,
			Pagination: result.Pagination,
		})
		return
	}

	trackings, err := service.GetAll(r.Context())
	if err != nil {
		log.Error().Err(err).Msg("Failed to list tracking entries")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}

	trackingResponses := make([]trackingResponse, len(trackings))
	for i, tracking := range trackings {
		trackingResponses[i] = TrackingResponse(tracking)
	}

	response.JSON(w, http.StatusOK, trackingResponses)
}

func GetTracking(service IService, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	tracking, err := service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrTrackingNotFound) {
			response.NotFound(w, err.Error())
			return
		}
		log.Error().Err(err).Msg("Failed to get tracking entry")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}

	response.JSON(w, http.StatusOK, TrackingResponse(*tracking))
}

func GetTrackingByCargoID(service IService, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	cargoIDStr := vars["cargoID"]

	cargoID, err := strconv.Atoi(cargoIDStr)
	if err != nil {
		response.BadRequest(w, "invalid cargo id")
		return
	}

	if pagination.HasPaginationParams(r) {
		params := pagination.ParseParams(r)
		result, err := service.GetByCargoIDPaginated(r.Context(), cargoID, params)
		if err != nil {
			log.Error().Err(err).Msg("Failed to get paginated tracking entries by cargo ID")
			response.InternalError(w, http.StatusText(http.StatusInternalServerError))
			return
		}

		trackingResponses := make([]trackingResponse, 0, len(result.Data))
		for _, tracking := range result.Data {
			trackingResponses = append(trackingResponses, TrackingResponse(tracking))
		}

		response.JSON(w, http.StatusOK, pagination.Result[trackingResponse]{
			Data:       trackingResponses,
			Pagination: result.Pagination,
		})
		return
	}

	trackings, err := service.GetByCargoID(r.Context(), cargoID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get tracking entries by cargo ID")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}

	trackingResponses := make([]trackingResponse, len(trackings))
	for i, tracking := range trackings {
		trackingResponses[i] = TrackingResponse(tracking)
	}

	response.JSON(w, http.StatusOK, trackingResponses)
}
