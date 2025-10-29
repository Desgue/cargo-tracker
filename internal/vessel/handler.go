package vessel

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(vessels); err != nil {
		log.Error().Err(err).Msg("Failed to encode vessels")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
}

func GetVessel(service IVesselService, w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid Vessel Id", http.StatusBadRequest)
		return
	}
	vessel, err := service.GetByID(id)
	if errors.Is(err, ErrVesselNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		log.Error().Err(err).Int("id", id).Msg("Failed to get vessel from service")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(vessel); err != nil {
		log.Error().Err(err).Msg("Failed to encode vessel")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
}
