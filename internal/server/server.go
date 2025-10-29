package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/defermenot/cargo-tracker/internal/vessel"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

type Server struct {
	router        *mux.Router
	server        *http.Server
	vesselService vessel.IVesselService
}

func New(port string, vesselService vessel.IVesselService) *Server {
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
		router:        router,
		server:        srv,
		vesselService: vesselService,
	}

	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.router.HandleFunc("/health", HealthCheck).Methods("GET")

	s.router.HandleFunc("/vessels", func(w http.ResponseWriter, r *http.Request) {
		vessel.ListVessels(s.vesselService, w, r)
	}).Methods("GET")

	s.router.HandleFunc("/vessels/{id}", func(w http.ResponseWriter, r *http.Request) {
		vessel.GetVessel(s.vesselService, w, r)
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
