package vessel

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/defermenot/cargo-tracker/internal/response"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

type IVesselService interface {
	GetAll() ([]Vessel, error)
	GetByID(id int) (*Vessel, error)
}

func ListVessels(service IVesselService, w http.ResponseWriter, r *http.Request) {
	vessels, err := service.GetAll()
	if err != nil {
		log.Error().Err(err).Msg("Failed to get vessels from service")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}
	response.JSON(w, http.StatusOK, vessels)
}

func GetVessel(service IVesselService, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.BadRequest(w, ErrInvalidVesselID.Error())
		return
	}
	vessel, err := service.GetByID(id)
	if errors.Is(err, ErrVesselNotFound) {
		response.NotFound(w, err.Error())
		return
	}
	if err != nil {
		log.Error().Err(err).Int("id", id).Msg("Failed to get vessel from service")
		response.InternalError(w, http.StatusText(http.StatusInternalServerError))
		return
	}
	response.JSON(w, http.StatusOK, vessel)
}
