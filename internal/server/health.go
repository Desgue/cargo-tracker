package server

import (
	"net/http"

	"github.com/defermenot/cargo-tracker/internal/response"
)

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	response.Text(w, http.StatusOK, http.StatusText(http.StatusOK))
}
