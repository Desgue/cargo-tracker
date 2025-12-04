package cargo

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func setupTestDB(t *testing.T) (*sqlx.DB, func()) {
	ctx := context.Background()

	postgresContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithInitScripts(
			filepath.Join("testdata", "migration.sql"),
			filepath.Join("testdata", "seed.sql"),
		),
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2),
		),
	)
	require.NoError(t, err)

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := sqlx.Connect("postgres", connStr)
	require.NoError(t, err)

	cleanup := func() {
		_ = db.Close()
		_ = testcontainers.TerminateContainer(postgresContainer)
	}

	return db, cleanup
}

func TestPostgresStorage_GetAll(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	result, err := storage.GetAll(context.Background(), pagination.Params{Limit: 20, Offset: 0})
	require.NoError(t, err)
	assert.Len(t, result.Data, 3)

	assert.Equal(t, 1, result.Data[0].ID)
	assert.Equal(t, "11111111-1111-1111-1111-111111111111", result.Data[0].VesselID)
	assert.Equal(t, "Electronics", result.Data[0].Description)
	assert.Equal(t, "Shanghai", result.Data[0].Origin)
	assert.Equal(t, "Rotterdam", result.Data[0].Destination)
	assert.Equal(t, StatusPending, result.Data[0].Status)

	assert.Equal(t, 2, result.Data[1].ID)
	assert.Equal(t, "Furniture", result.Data[1].Description)
	assert.Equal(t, StatusInTransit, result.Data[1].Status)

	assert.Equal(t, 3, result.Data[2].ID)
	assert.Equal(t, "Machinery", result.Data[2].Description)
	assert.Equal(t, StatusDelivered, result.Data[2].Status)
}

func TestPostgresStorage_GetByID(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	cargo, err := storage.GetByID(context.Background(), 2)
	require.NoError(t, err)
	assert.NotNil(t, cargo)
	assert.Equal(t, 2, cargo.ID)
	assert.Equal(t, "11111111-1111-1111-1111-111111111111", cargo.VesselID)
	assert.Equal(t, "Furniture", cargo.Description)
	assert.Equal(t, "Singapore", cargo.Origin)
	assert.Equal(t, "Los Angeles", cargo.Destination)
	assert.Equal(t, StatusInTransit, cargo.Status)
}

func TestPostgresStorage_GetByID_NotFound(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	cargo, err := storage.GetByID(context.Background(), 999)
	assert.Error(t, err)
	assert.Equal(t, ErrCargoNotFound, err)
	assert.Nil(t, cargo)
}

func TestPostgresStorage_Create(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	newCargo := Cargo{
		VesselID:    "11111111-1111-1111-1111-111111111111",
		Description: "Test Cargo",
		Origin:      "Tokyo",
		Destination: "Sydney",
		Status:      StatusPending,
	}

	created, err := storage.Create(context.Background(), newCargo)
	require.NoError(t, err)
	assert.NotNil(t, created)
	assert.NotZero(t, created.ID)
	assert.Equal(t, newCargo.VesselID, created.VesselID)
	assert.Equal(t, newCargo.Description, created.Description)
	assert.Equal(t, newCargo.Origin, created.Origin)
	assert.Equal(t, newCargo.Destination, created.Destination)
	assert.Equal(t, newCargo.Status, created.Status)

	// Verify it was actually saved
	fetched, err := storage.GetByID(context.Background(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, fetched.ID)
	assert.Equal(t, created.Description, fetched.Description)
}

func TestPostgresStorage_Create_VesselNotFound(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	newCargo := Cargo{
		VesselID:    "99999999-9999-9999-9999-999999999999", // Non-existent vessel
		Description: "Test Cargo",
		Origin:      "Tokyo",
		Destination: "Sydney",
		Status:      StatusPending,
	}

	created, err := storage.Create(context.Background(), newCargo)
	assert.Error(t, err)
	assert.Equal(t, ErrVesselNotFound, err)
	assert.Nil(t, created)
}

func TestPostgresStorage_UpdateStatus(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	// Update status of cargo with ID 1 from pending to in_transit
	updated, err := storage.UpdateStatus(context.Background(), 1, StatusInTransit)
	require.NoError(t, err)
	assert.NotNil(t, updated)
	assert.Equal(t, 1, updated.ID)
	assert.Equal(t, StatusInTransit, updated.Status)

	// Verify the update persisted
	fetched, err := storage.GetByID(context.Background(), 1)
	require.NoError(t, err)
	assert.Equal(t, StatusInTransit, fetched.Status)
}

func TestPostgresStorage_UpdateStatus_NotFound(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	updated, err := storage.UpdateStatus(context.Background(), 999, StatusDelivered)
	assert.Error(t, err)
	assert.Equal(t, ErrCargoNotFound, err)
	assert.Nil(t, updated)
}
