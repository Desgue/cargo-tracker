package vessel_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/defermenot/cargo-tracker/internal/response"
	"github.com/defermenot/cargo-tracker/internal/vessel"
	"github.com/defermenot/cargo-tracker/internal/vessel/mocks"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestListVessels(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		expectedVessels := []vessel.Vessel{
			{ID: uuid.New().String(), Name: "Vessel A", Capacity: 1000, CurrentLocation: "Port A"},
			{ID: uuid.New().String(), Name: "Vessel B", Capacity: 2000, CurrentLocation: "Port B"},
		}

		mockService.EXPECT().GetAll(mock.Anything, mock.Anything).Return(&pagination.Result[vessel.Vessel]{
			Data: expectedVessels,
			Pagination: pagination.Response{
				Limit:   20,
				Offset:  0,
				HasNext: false,
			},
		}, nil)

		req := httptest.NewRequest(http.MethodGet, "/vessels", nil)
		w := httptest.NewRecorder()

		vessel.ListVessels(mockService, w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response struct {
			Data       []vessel.VesselResponse `json:"data"`
			Pagination map[string]any          `json:"pagination"`
		}
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Len(t, response.Data, 2)
		assert.Equal(t, "Vessel A", response.Data[0].Name)
	})

	t.Run("service error", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().GetAll(mock.Anything, mock.Anything).Return(nil, serviceErr)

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
		mockService := mocks.NewMockIService(t)
		validID := "11111111-1111-1111-1111-111111111111"
		expectedVessel := &vessel.Vessel{
			ID:              validID,
			Name:            "Vessel A",
			Capacity:        1000,
			CurrentLocation: "Port A",
		}

		mockService.EXPECT().GetByID(mock.Anything, validID).Return(expectedVessel, nil)

		req := httptest.NewRequest(http.MethodGet, "/vessels/"+validID, nil)
		req = mux.SetURLVars(req, map[string]string{"id": validID})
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
		mockService := mocks.NewMockIService(t)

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
		mockService := mocks.NewMockIService(t)
		nonExistentID := "99999999-9999-9999-9999-999999999999"

		mockService.EXPECT().GetByID(mock.Anything, nonExistentID).Return(nil, vessel.ErrVesselNotFound)

		req := httptest.NewRequest(http.MethodGet, "/vessels/"+nonExistentID, nil)
		req = mux.SetURLVars(req, map[string]string{"id": nonExistentID})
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
		mockService := mocks.NewMockIService(t)
		validID := "22222222-2222-2222-2222-222222222222"
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().GetByID(mock.Anything, validID).Return(nil, serviceErr)

		req := httptest.NewRequest(http.MethodGet, "/vessels/"+validID, nil)
		req = mux.SetURLVars(req, map[string]string{"id": validID})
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

func TestCreateVessel(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		reqBody := vessel.CreateVesselRequest{
			Name:            "New Vessel",
			Capacity:        5000,
			CurrentLocation: "Port X",
		}
		expectedVessel := &vessel.Vessel{
			ID:              "123e4567-e89b-12d3-a456-426614174000",
			Name:            "New Vessel",
			Capacity:        5000,
			CurrentLocation: "Port X",
		}

		mockService.EXPECT().Create(mock.Anything, vessel.Vessel{
			Name:            reqBody.Name,
			Capacity:        reqBody.Capacity,
			CurrentLocation: reqBody.CurrentLocation,
		}).Return(expectedVessel, nil)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/vessels", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		vessel.CreateVessel(mockService, w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response map[string]any
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Equal(t, "New Vessel", response["name"])
		assert.Equal(t, float64(5000), response["capacity"])
		assert.Equal(t, "Port X", response["current_location"])
	})
}
