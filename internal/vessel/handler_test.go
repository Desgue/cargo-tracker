package vessel_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/defermenot/cargo-tracker/internal/response"
	"github.com/defermenot/cargo-tracker/internal/vessel"
	"github.com/defermenot/cargo-tracker/internal/vessel/mocks"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

func TestListVessels(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIVesselService(t)
		expectedVessels := []vessel.Vessel{
			{ID: 1, Name: "Vessel A", Capacity: 1000, CurrentLocation: "Port A"},
			{ID: 2, Name: "Vessel B", Capacity: 2000, CurrentLocation: "Port B"},
		}

		mockService.EXPECT().GetAll().Return(expectedVessels, nil)

		req := httptest.NewRequest(http.MethodGet, "/vessels", nil)
		w := httptest.NewRecorder()

		vessel.ListVessels(mockService, w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var actualVessels []vessel.Vessel
		err := json.NewDecoder(w.Body).Decode(&actualVessels)
		assert.NoError(t, err)
		assert.Equal(t, expectedVessels, actualVessels)
	})

	t.Run("service error", func(t *testing.T) {
		mockService := mocks.NewMockIVesselService(t)
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().GetAll().Return(nil, serviceErr)

		req := httptest.NewRequest(http.MethodGet, "/vessels", nil)
		w := httptest.NewRecorder()

		vessel.ListVessels(mockService, w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusText(http.StatusInternalServerError), errResp.Error)
	})
}

func TestGetVessel(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIVesselService(t)
		expectedVessel := &vessel.Vessel{
			ID:              1,
			Name:            "Vessel A",
			Capacity:        1000,
			CurrentLocation: "Port A",
		}

		mockService.EXPECT().GetByID(1).Return(expectedVessel, nil)

		req := httptest.NewRequest(http.MethodGet, "/vessels/1", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "1"})
		w := httptest.NewRecorder()

		vessel.GetVessel(mockService, w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var actualVessel vessel.Vessel
		err := json.NewDecoder(w.Body).Decode(&actualVessel)
		assert.NoError(t, err)
		assert.Equal(t, *expectedVessel, actualVessel)
	})

	t.Run("invalid id", func(t *testing.T) {
		mockService := mocks.NewMockIVesselService(t)

		req := httptest.NewRequest(http.MethodGet, "/vessels/abc", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "abc"})
		w := httptest.NewRecorder()

		vessel.GetVessel(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, vessel.ErrInvalidVesselID.Error(), errResp.Error)
	})

	t.Run("vessel not found", func(t *testing.T) {
		mockService := mocks.NewMockIVesselService(t)

		mockService.EXPECT().GetByID(999).Return(nil, vessel.ErrVesselNotFound)

		req := httptest.NewRequest(http.MethodGet, "/vessels/999", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "999"})
		w := httptest.NewRecorder()

		vessel.GetVessel(mockService, w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, vessel.ErrVesselNotFound.Error(), errResp.Error)
	})

	t.Run("service error", func(t *testing.T) {
		mockService := mocks.NewMockIVesselService(t)
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().GetByID(1).Return(nil, serviceErr)

		req := httptest.NewRequest(http.MethodGet, "/vessels/1", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "1"})
		w := httptest.NewRecorder()

		vessel.GetVessel(mockService, w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusText(http.StatusInternalServerError), errResp.Error)
	})
}
