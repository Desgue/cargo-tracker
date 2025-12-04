package vessel_test

import (
	"context"
	"testing"

	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/defermenot/cargo-tracker/internal/vessel"
	"github.com/defermenot/cargo-tracker/internal/vessel/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_GetAll(t *testing.T) {
	mockStorage := mocks.NewMockStorage(t)
	service := vessel.NewService(mockStorage)

	expectedVessels := []vessel.Vessel{
		{ID: "1", Name: "Vessel A", Capacity: 1000, CurrentLocation: "Port A"},
		{ID: "2", Name: "Vessel B", Capacity: 2000, CurrentLocation: "Port B"},
	}
	expectedResult := &pagination.Result[vessel.Vessel]{
		Data: expectedVessels,
		Pagination: pagination.Response{
			Limit:   20,
			Offset:  0,
			HasNext: false,
		},
	}

	mockStorage.EXPECT().GetAll(mock.Anything, mock.Anything).Return(expectedResult, nil)

	result, err := service.GetAll(context.Background(), pagination.Params{Limit: 20, Offset: 0})

	assert.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	assert.Len(t, result.Data, 2)
}

func TestService_GetByID(t *testing.T) {
	mockStorage := mocks.NewMockStorage(t)
	service := vessel.NewService(mockStorage)

	expectedVessel := &vessel.Vessel{
		ID:              "123",
		Name:            "Test Vessel",
		Capacity:        1500,
		CurrentLocation: "Port C",
	}

	mockStorage.EXPECT().GetByID(mock.Anything, "123").Return(expectedVessel, nil)

	result, err := service.GetByID(context.Background(), "123")

	assert.NoError(t, err)
	assert.Equal(t, expectedVessel, result)
}

func TestService_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mockStorage := mocks.NewMockStorage(t)
		service := vessel.NewService(mockStorage)

		newVessel := vessel.Vessel{
			Name:            "New Vessel",
			Capacity:        3000,
			CurrentLocation: "Port D",
		}
		expectedVessel := &vessel.Vessel{
			ID:              "456",
			Name:            "New Vessel",
			Capacity:        3000,
			CurrentLocation: "Port D",
		}

		mockStorage.EXPECT().Create(mock.Anything, newVessel).Return(expectedVessel, nil)

		result, err := service.Create(context.Background(), newVessel)

		assert.NoError(t, err)
		assert.Equal(t, expectedVessel, result)
	})

	t.Run("missing name", func(t *testing.T) {
		mockStorage := mocks.NewMockStorage(t)
		service := vessel.NewService(mockStorage)

		newVessel := vessel.Vessel{
			Name:            "",
			Capacity:        3000,
			CurrentLocation: "Port D",
		}

		result, err := service.Create(context.Background(), newVessel)

		assert.Error(t, err)
		assert.Equal(t, vessel.ErrMissingName, err)
		assert.Nil(t, result)
	})

	t.Run("invalid capacity", func(t *testing.T) {
		mockStorage := mocks.NewMockStorage(t)
		service := vessel.NewService(mockStorage)

		newVessel := vessel.Vessel{
			Name:            "New Vessel",
			Capacity:        0,
			CurrentLocation: "Port D",
		}

		result, err := service.Create(context.Background(), newVessel)

		assert.Error(t, err)
		assert.Equal(t, vessel.ErrInvalidCapacity, err)
		assert.Nil(t, result)
	})

	t.Run("missing location", func(t *testing.T) {
		mockStorage := mocks.NewMockStorage(t)
		service := vessel.NewService(mockStorage)

		newVessel := vessel.Vessel{
			Name:            "New Vessel",
			Capacity:        3000,
			CurrentLocation: "",
		}

		result, err := service.Create(context.Background(), newVessel)

		assert.Error(t, err)
		assert.Equal(t, vessel.ErrMissingLocation, err)
		assert.Nil(t, result)
	})
}
