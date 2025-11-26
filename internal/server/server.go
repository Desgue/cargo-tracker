package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/defermenot/cargo-tracker/internal/cargo"
	"github.com/defermenot/cargo-tracker/internal/tracking"
	"github.com/defermenot/cargo-tracker/internal/vessel"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

type Server struct {
	router          *mux.Router
	server          *http.Server
	vesselService   vessel.IService
	cargoService    cargo.IService
	trackingService tracking.IService
}

func New(
	port string,
	vesselService vessel.IService,
	cargoService cargo.IService,
	trackingService tracking.IService,
) *Server {

	router := mux.NewRouter()
	router.Use(Recovery())
	router.Use(Logging())

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	s := &Server{
		router:          router,
		server:          srv,
		vesselService:   vesselService,
		cargoService:    cargoService,
		trackingService: trackingService,
	}

	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.router.HandleFunc("/health", HealthCheck).Methods("GET")

	s.router.HandleFunc("/vessels", func(w http.ResponseWriter, r *http.Request) {
		vessel.ListVessels(s.vesselService, w, r)
	}).Methods("GET")

	s.router.HandleFunc("/vessels", func(w http.ResponseWriter, r *http.Request) {
		vessel.CreateVessel(s.vesselService, w, r)
	}).Methods("POST")

	s.router.HandleFunc("/vessels/{id}", func(w http.ResponseWriter, r *http.Request) {
		vessel.GetVessel(s.vesselService, w, r)
	}).Methods("GET")

	s.router.HandleFunc("/cargos", func(w http.ResponseWriter, r *http.Request) {
		cargo.ListCargos(s.cargoService, w, r)
	}).Methods("GET")

	s.router.HandleFunc("/cargos", func(w http.ResponseWriter, r *http.Request) {
		cargo.CreateCargo(s.cargoService, w, r)
	}).Methods("POST")

	s.router.HandleFunc("/cargos/{id}", func(w http.ResponseWriter, r *http.Request) {
		cargo.GetCargo(s.cargoService, w, r)
	}).Methods("GET")

	s.router.HandleFunc("/cargos/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		cargo.UpdateCargoStatus(s.cargoService, w, r)
	}).Methods("PUT")

	s.router.HandleFunc("/tracking", func(w http.ResponseWriter, r *http.Request) {
		tracking.ListTracking(s.trackingService, w, r)
	}).Methods("GET")

	s.router.HandleFunc("/tracking", func(w http.ResponseWriter, r *http.Request) {
		tracking.CreateTracking(s.trackingService, w, r)
	}).Methods("POST")

	s.router.HandleFunc("/tracking/{id}", func(w http.ResponseWriter, r *http.Request) {
		tracking.GetTracking(s.trackingService, w, r)
	}).Methods("GET")

	s.router.HandleFunc("/tracking/cargo/{cargoID}", func(w http.ResponseWriter, r *http.Request) {
		tracking.GetTrackingByCargoID(s.trackingService, w, r)
	}).Methods("GET")
}

func (s *Server) Start() error {
	log.Info().Str("addr", s.server.Addr).Msg("Starting server")
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	log.Info().Msg("Shutting down server")
	return s.server.Shutdown(ctx)
}
