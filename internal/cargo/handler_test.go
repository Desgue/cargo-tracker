package cargo_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/defermenot/cargo-tracker/internal/cargo"
	"github.com/defermenot/cargo-tracker/internal/cargo/mocks"
	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/defermenot/cargo-tracker/internal/response"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateCargo(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		reqBody := cargo.CreateCargoRequest{
			Description: "Electronics",
			Origin:      "Shanghai",
			Destination: "Los Angeles",
		}
		expectedCargo := &cargo.Cargo{
			ID:          1,
			Description: "Electronics",
			Origin:      "Shanghai",
			Destination: "Los Angeles",
			Status:      cargo.StatusPending,
		}

		mockService.EXPECT().Create(mock.Anything, cargo.Cargo{
			Description: reqBody.Description,
			Origin:      reqBody.Origin,
			Destination: reqBody.Destination,
			VesselID:    reqBody.VesselID,
		}).Return(expectedCargo, nil)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/cargo", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		cargo.CreateCargo(mockService, w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response map[string]any
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Equal(t, "Electronics", response["description"])
		assert.Equal(t, "Shanghai", response["origin"])
		assert.Equal(t, "Los Angeles", response["destination"])
	})

	t.Run("invalid json body", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)

		req := httptest.NewRequest(http.MethodPost, "/cargo", bytes.NewBufferString("invalid json"))
		w := httptest.NewRecorder()

		cargo.CreateCargo(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, "invalid request body", errResp.Error)
	})

	t.Run("missing tracking id", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		reqBody := cargo.CreateCargoRequest{
			Description: "Electronics",
			Origin:      "Shanghai",
			Destination: "Los Angeles",
		}

		mockService.EXPECT().Create(mock.Anything, cargo.Cargo{
			Description: reqBody.Description,
			Origin:      reqBody.Origin,
			Destination: reqBody.Destination,
		}).Return(nil, cargo.ErrMissingTrackingID)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/cargo", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		cargo.CreateCargo(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, cargo.ErrMissingTrackingID.Error(), errResp.Error)
	})

	t.Run("missing origin", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		reqBody := cargo.CreateCargoRequest{

			Description: "Electronics",
			Destination: "Los Angeles",
		}

		mockService.EXPECT().Create(mock.Anything, cargo.Cargo{

			Description: reqBody.Description,
			Destination: reqBody.Destination,
		}).Return(nil, cargo.ErrMissingOrigin)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/cargo", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		cargo.CreateCargo(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, cargo.ErrMissingOrigin.Error(), errResp.Error)
	})

	t.Run("missing destination", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		reqBody := cargo.CreateCargoRequest{

			Description: "Electronics",
			Origin:      "Shanghai",
		}

		mockService.EXPECT().Create(mock.Anything, cargo.Cargo{

			Description: reqBody.Description,
			Origin:      reqBody.Origin,
		}).Return(nil, cargo.ErrMissingDestination)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/cargo", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		cargo.CreateCargo(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, cargo.ErrMissingDestination.Error(), errResp.Error)
	})

	t.Run("service error", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		reqBody := cargo.CreateCargoRequest{

			Description: "Electronics",
			Origin:      "Shanghai",
			Destination: "Los Angeles",
		}
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().Create(mock.Anything, cargo.Cargo{

			Description: reqBody.Description,
			Origin:      reqBody.Origin,
			Destination: reqBody.Destination,
		}).Return(nil, serviceErr)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPost, "/cargo", bytes.NewBuffer(body))
		w := httptest.NewRecorder()

		cargo.CreateCargo(mockService, w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusText(http.StatusInternalServerError), errResp.Error)
	})
}

func TestListCargos(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		expectedCargos := []cargo.Cargo{
			{ID: 1, Description: "Electronics", Origin: "Shanghai", Destination: "LA", Status: cargo.StatusPending},
			{ID: 2, Description: "Furniture", Origin: "Tokyo", Destination: "NYC", Status: cargo.StatusInTransit},
		}

		mockService.EXPECT().GetAll(mock.Anything, mock.Anything).Return(&pagination.Result[cargo.Cargo]{
			Data: expectedCargos,
			Pagination: pagination.Response{
				Limit:   20,
				Offset:  0,
				HasNext: false,
			},
		}, nil)

		req := httptest.NewRequest(http.MethodGet, "/cargo", nil)
		w := httptest.NewRecorder()

		cargo.ListCargos(mockService, w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response struct {
			Data       []map[string]any       `json:"data"`
			Pagination map[string]any         `json:"pagination"`
		}
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Len(t, response.Data, 2)
		assert.Equal(t, "Electronics", response.Data[0]["description"])
	})

	t.Run("service error", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().GetAll(mock.Anything, mock.Anything).Return(nil, serviceErr)

		req := httptest.NewRequest(http.MethodGet, "/cargo", nil)
		w := httptest.NewRecorder()

		cargo.ListCargos(mockService, w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusText(http.StatusInternalServerError), errResp.Error)
	})
}

func TestGetCargo(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		expectedCargo := &cargo.Cargo{
			ID: 1,

			Description: "Electronics",
			Origin:      "Shanghai",
			Destination: "Los Angeles",
			Status:      cargo.StatusPending,
		}

		mockService.EXPECT().GetByID(mock.Anything,1).Return(expectedCargo, nil)

		req := httptest.NewRequest(http.MethodGet, "/cargo/1", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "1"})
		w := httptest.NewRecorder()

		cargo.GetCargo(mockService, w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var actualCargo cargo.Cargo
		err := json.NewDecoder(w.Body).Decode(&actualCargo)
		assert.NoError(t, err)
		assert.Equal(t, *expectedCargo, actualCargo)
	})

	t.Run("invalid id", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)

		req := httptest.NewRequest(http.MethodGet, "/cargo/abc", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "abc"})
		w := httptest.NewRecorder()

		cargo.GetCargo(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, cargo.ErrInvalidCargoID.Error(), errResp.Error)
	})

	t.Run("cargo not found", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)

		mockService.EXPECT().GetByID(mock.Anything,999).Return(nil, cargo.ErrCargoNotFound)

		req := httptest.NewRequest(http.MethodGet, "/cargo/999", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "999"})
		w := httptest.NewRecorder()

		cargo.GetCargo(mockService, w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, cargo.ErrCargoNotFound.Error(), errResp.Error)
	})

	t.Run("service error", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().GetByID(mock.Anything,1).Return(nil, serviceErr)

		req := httptest.NewRequest(http.MethodGet, "/cargo/1", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "1"})
		w := httptest.NewRecorder()

		cargo.GetCargo(mockService, w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusText(http.StatusInternalServerError), errResp.Error)
	})
}

func TestUpdateCargoStatus(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		reqBody := cargo.UpdateStatusRequest{
			Status: cargo.StatusInTransit,
		}
		expectedCargo := &cargo.Cargo{
			ID: 1,

			Description: "Electronics",
			Origin:      "Shanghai",
			Destination: "Los Angeles",
			Status:      cargo.StatusInTransit,
		}

		mockService.EXPECT().UpdateStatus(mock.Anything,1, cargo.StatusInTransit).Return(expectedCargo, nil)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPatch, "/cargo/1/status", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"id": "1"})
		w := httptest.NewRecorder()

		cargo.UpdateCargoStatus(mockService, w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var actualCargo cargo.Cargo
		err := json.NewDecoder(w.Body).Decode(&actualCargo)
		assert.NoError(t, err)
		assert.Equal(t, *expectedCargo, actualCargo)
	})

	t.Run("invalid id", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		reqBody := cargo.UpdateStatusRequest{
			Status: cargo.StatusInTransit,
		}

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPatch, "/cargo/abc/status", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"id": "abc"})
		w := httptest.NewRecorder()

		cargo.UpdateCargoStatus(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, cargo.ErrInvalidCargoID.Error(), errResp.Error)
	})

	t.Run("invalid json body", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)

		req := httptest.NewRequest(http.MethodPatch, "/cargo/1/status", bytes.NewBufferString("invalid json"))
		req = mux.SetURLVars(req, map[string]string{"id": "1"})
		w := httptest.NewRecorder()

		cargo.UpdateCargoStatus(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, "invalid request body", errResp.Error)
	})

	t.Run("cargo not found", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		reqBody := cargo.UpdateStatusRequest{
			Status: cargo.StatusInTransit,
		}

		mockService.EXPECT().UpdateStatus(mock.Anything,999, cargo.StatusInTransit).Return(nil, cargo.ErrCargoNotFound)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPatch, "/cargo/999/status", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"id": "999"})
		w := httptest.NewRecorder()

		cargo.UpdateCargoStatus(mockService, w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, cargo.ErrCargoNotFound.Error(), errResp.Error)
	})

	t.Run("invalid status", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		reqBody := cargo.UpdateStatusRequest{
			Status: "Invalid Status",
		}

		mockService.EXPECT().UpdateStatus(mock.Anything,1, cargo.Status("Invalid Status")).Return(nil, cargo.ErrInvalidStatus)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPatch, "/cargo/1/status", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"id": "1"})
		w := httptest.NewRecorder()

		cargo.UpdateCargoStatus(mockService, w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, cargo.ErrInvalidStatus.Error(), errResp.Error)
	})

	t.Run("service error", func(t *testing.T) {
		mockService := mocks.NewMockIService(t)
		reqBody := cargo.UpdateStatusRequest{
			Status: cargo.StatusInTransit,
		}
		serviceErr := errors.New("database connection failed")

		mockService.EXPECT().UpdateStatus(mock.Anything,1, cargo.StatusInTransit).Return(nil, serviceErr)

		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest(http.MethodPatch, "/cargo/1/status", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"id": "1"})
		w := httptest.NewRecorder()

		cargo.UpdateCargoStatus(mockService, w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var errResp response.ErrorResponse
		err := json.NewDecoder(w.Body).Decode(&errResp)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusText(http.StatusInternalServerError), errResp.Error)
	})
}
