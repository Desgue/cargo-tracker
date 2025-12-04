package tracking_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/defermenot/cargo-tracker/internal/response"
	"github.com/defermenot/cargo-tracker/internal/tracking"
	"github.com/defermenot/cargo-tracker/internal/tracking/mocks"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateTracking(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		now := time.Now().UTC()
		reqBody := tracking.CreateTrackingRequest{
			CargoID:   123,
			Location:  "Port A",
			Status:    tracking.StatusInTransit,
			Timestamp: now,
		}
		expectedTracking := &tracking.Tracking{
			ID:        "tracking-123",
			CargoID:   123,
			Location:  "Port A",
			Status:    tracking.StatusInTransit,
			Timestamp: now,
		}

		mockService.EXPECT().Create(mock.Anything, tracking.Tracking{
			CargoID:   reqBody.CargoID,
			Location:  reqBody.Location,
			Status:    reqBody.Status,
			Timestamp: reqBody.Timestamp,
		}).Return(expectedTracking, nil)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/tracking", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		tracking.CreateTracking(mockService, w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response map[string]any
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Equal(t, float64(123), response["cargo_id"])
		assert.Equal(t, "Port A", response["location"])
		assert.Equal(t, "in_transit", response["status"])
	})

	t.Run("invalid json body", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)

		req := httptest.NewRequest(http.MethodPost, "/tracking", bytes.NewBufferString("invalid json"))
		w := httptest.NewRecorder()

		tracking.CreateTracking(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, "invalid request body", errResp.Error)
	})

	t.Run("missing cargo id", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		now := time.Now().UTC()
		reqBody := tracking.CreateTrackingRequest{
			Location:  "Port A",
			Status:    tracking.StatusInTransit,
			Timestamp: now,
		}

		mockService.EXPECT().Create(mock.Anything, tracking.Tracking{
			Location:  reqBody.Location,
			Status:    reqBody.Status,
			Timestamp: reqBody.Timestamp,
		}).Return(nil, tracking.ErrMissingCargoID)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/tracking", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		tracking.CreateTracking(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, tracking.ErrMissingCargoID.Error(), errResp.Error)
	})

	t.Run("missing location", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		now := time.Now().UTC()
		reqBody := tracking.CreateTrackingRequest{
			CargoID:   123,
			Status:    tracking.StatusInTransit,
			Timestamp: now,
		}

		mockService.EXPECT().Create(mock.Anything, tracking.Tracking{
			CargoID:   reqBody.CargoID,
			Status:    reqBody.Status,
			Timestamp: reqBody.Timestamp,
		}).Return(nil, tracking.ErrMissingLocation)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/tracking", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		tracking.CreateTracking(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, tracking.ErrMissingLocation.Error(), errResp.Error)
	})

	t.Run("invalid status", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		now := time.Now().UTC()
		reqBody := tracking.CreateTrackingRequest{
			CargoID:   123,
			Location:  "Port A",
			Status:    "invalid_status",
			Timestamp: now,
		}

		mockService.EXPECT().Create(mock.Anything, tracking.Tracking{
			CargoID:   reqBody.CargoID,
			Location:  reqBody.Location,
			Status:    reqBody.Status,
			Timestamp: reqBody.Timestamp,
		}).Return(nil, tracking.ErrInvalidStatus)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/tracking", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		tracking.CreateTracking(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, tracking.ErrInvalidStatus.Error(), errResp.Error)
	})

	t.Run("service error", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		now := time.Now().UTC()
		reqBody := tracking.CreateTrackingRequest{
			CargoID:   123,
			Location:  "Port A",
			Status:    tracking.StatusInTransit,
			Timestamp: now,
		}
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().Create(mock.Anything, tracking.Tracking{
			CargoID:   reqBody.CargoID,
			Location:  reqBody.Location,
			Status:    reqBody.Status,
			Timestamp: reqBody.Timestamp,
		}).Return(nil, serviceErr)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/tracking", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		tracking.CreateTracking(mockService, w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusText(http.StatusInternalServerError), errResp.Error)
	})
}

func TestListTracking(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		now := time.Now().UTC()
		expectedTrackings := []tracking.Tracking{
			{ID: "tracking-1", CargoID: 1, Location: "Port A", Status: tracking.StatusInTransit, Timestamp: now},
			{ID: "tracking-2", CargoID: 2, Location: "Port B", Status: tracking.StatusDelivered, Timestamp: now},
		}

		mockService.EXPECT().GetAll(mock.Anything, mock.Anything).Return(&pagination.Result[tracking.Tracking]{
			Data: expectedTrackings,
			Pagination: pagination.Response{
				Limit:   20,
				Offset:  0,
				HasNext: false,
			},
		}, nil)

		req := httptest.NewRequest(http.MethodGet, "/tracking", nil)
		w := httptest.NewRecorder()

		tracking.ListTracking(mockService, w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response struct {
			Data       []map[string]any `json:"data"`
			Pagination map[string]any   `json:"pagination"`
		}
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Len(t, response.Data, 2)
		assert.Equal(t, float64(1), response.Data[0]["cargo_id"])
		assert.Equal(t, "Port A", response.Data[0]["location"])
	})

	t.Run("service error", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().GetAll(mock.Anything, mock.Anything).Return(nil, serviceErr)

		req := httptest.NewRequest(http.MethodGet, "/tracking", nil)
		w := httptest.NewRecorder()

		tracking.ListTracking(mockService, w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusText(http.StatusInternalServerError), errResp.Error)
	})
}

func TestGetTracking(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		now := time.Now().UTC()
		expectedTracking := &tracking.Tracking{
			ID:        "tracking-123",
			CargoID:   123,
			Location:  "Port A",
			Status:    tracking.StatusInTransit,
			Timestamp: now,
		}

		mockService.EXPECT().GetByID(mock.Anything,"tracking-123").Return(expectedTracking, nil)

		req := httptest.NewRequest(http.MethodGet, "/tracking/tracking-123", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "tracking-123"})
		w := httptest.NewRecorder()

		tracking.GetTracking(mockService, w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response map[string]any
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Equal(t, "tracking-123", response["id"])
		assert.Equal(t, float64(123), response["cargo_id"])
		assert.Equal(t, "Port A", response["location"])
	})

	t.Run("tracking not found", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)

		mockService.EXPECT().GetByID(mock.Anything,"tracking-999").Return(nil, tracking.ErrTrackingNotFound)

		req := httptest.NewRequest(http.MethodGet, "/tracking/tracking-999", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "tracking-999"})
		w := httptest.NewRecorder()

		tracking.GetTracking(mockService, w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, tracking.ErrTrackingNotFound.Error(), errResp.Error)
	})

	t.Run("service error", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().GetByID(mock.Anything,"tracking-123").Return(nil, serviceErr)

		req := httptest.NewRequest(http.MethodGet, "/tracking/tracking-123", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "tracking-123"})
		w := httptest.NewRecorder()

		tracking.GetTracking(mockService, w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusText(http.StatusInternalServerError), errResp.Error)
	})
}

func TestGetTrackingByCargoID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		now := time.Now().UTC()
		expectedTrackings := []tracking.Tracking{
			{ID: "tracking-1", CargoID: 123, Location: "Port A", Status: tracking.StatusInTransit, Timestamp: now},
			{ID: "tracking-2", CargoID: 123, Location: "Port B", Status: tracking.StatusDelivered, Timestamp: now},
		}

		mockService.EXPECT().GetByCargoID(mock.Anything, 123, mock.Anything).Return(&pagination.Result[tracking.Tracking]{
			Data: expectedTrackings,
			Pagination: pagination.Response{
				Limit:   20,
				Offset:  0,
				HasNext: false,
			},
		}, nil)

		req := httptest.NewRequest(http.MethodGet, "/tracking/cargo/123", nil)
		req = mux.SetURLVars(req, map[string]string{"cargoID": "123"})
		w := httptest.NewRecorder()

		tracking.GetTrackingByCargoID(mockService, w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response struct {
			Data       []map[string]any `json:"data"`
			Pagination map[string]any   `json:"pagination"`
		}
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Len(t, response.Data, 2)
		assert.Equal(t, float64(123), response.Data[0]["cargo_id"])
		assert.Equal(t, "Port A", response.Data[0]["location"])
	})

	t.Run("service error", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().GetByCargoID(mock.Anything, 123, mock.Anything).Return(nil, serviceErr)

		req := httptest.NewRequest(http.MethodGet, "/tracking/cargo/123", nil)
		req = mux.SetURLVars(req, map[string]string{"cargoID": "123"})
		w := httptest.NewRecorder()

		tracking.GetTrackingByCargoID(mockService, w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusText(http.StatusInternalServerError), errResp.Error)
	})
}
