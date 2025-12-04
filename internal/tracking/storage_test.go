package tracking

import (
	"context"
	"path/filepath"
	"testing"
	"time"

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

	// Ordered by timestamp DESC, so most recent first
	assert.Equal(t, "cccccccc-cccc-cccc-cccc-cccccccccccc", result.Data[0].ID)
	assert.Equal(t, 2, result.Data[0].CargoID)
	assert.Equal(t, "Port B", result.Data[0].Location)
	assert.Equal(t, StatusDelivered, result.Data[0].Status)

	assert.Equal(t, "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", result.Data[1].ID)
	assert.Equal(t, 1, result.Data[1].CargoID)
	assert.Equal(t, StatusInTransit, result.Data[1].Status)

	assert.Equal(t, "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", result.Data[2].ID)
	assert.Equal(t, 1, result.Data[2].CargoID)
	assert.Equal(t, StatusPending, result.Data[2].Status)
}

func TestPostgresStorage_GetByID(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	tracking, err := storage.GetByID(context.Background(), "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	require.NoError(t, err)
	assert.NotNil(t, tracking)
	assert.Equal(t, "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", tracking.ID)
	assert.Equal(t, 1, tracking.CargoID)
	assert.Equal(t, "Atlantic Ocean", tracking.Location)
	assert.Equal(t, StatusInTransit, tracking.Status)
}

func TestPostgresStorage_GetByID_NotFound(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	tracking, err := storage.GetByID(context.Background(), "99999999-9999-9999-9999-999999999999")
	assert.Error(t, err)
	assert.Equal(t, ErrTrackingNotFound, err)
	assert.Nil(t, tracking)
}

func TestPostgresStorage_GetByCargoID(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	result, err := storage.GetByCargoID(context.Background(), 1, pagination.Params{Limit: 20, Offset: 0})
	require.NoError(t, err)
	assert.Len(t, result.Data, 2)

	// Ordered by timestamp DESC
	assert.Equal(t, "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", result.Data[0].ID)
	assert.Equal(t, StatusInTransit, result.Data[0].Status)

	assert.Equal(t, "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", result.Data[1].ID)
	assert.Equal(t, StatusPending, result.Data[1].Status)
}

func TestPostgresStorage_GetByCargoID_NoResults(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	result, err := storage.GetByCargoID(context.Background(), 999, pagination.Params{Limit: 20, Offset: 0})
	require.NoError(t, err)
	assert.Empty(t, result.Data)
}

func TestPostgresStorage_Create(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	newTracking := Tracking{
		CargoID:   1,
		Location:  "Port C",
		Status:    StatusDelivered,
		Timestamp: time.Now().UTC(),
	}

	created, err := storage.Create(context.Background(), newTracking)
	require.NoError(t, err)
	assert.NotNil(t, created)
	assert.NotEmpty(t, created.ID)
	assert.Equal(t, newTracking.CargoID, created.CargoID)
	assert.Equal(t, newTracking.Location, created.Location)
	assert.Equal(t, newTracking.Status, created.Status)

	// Verify it was actually saved
	fetched, err := storage.GetByID(context.Background(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, fetched.ID)
	assert.Equal(t, created.Location, fetched.Location)
}

func TestPostgresStorage_Create_CargoNotFound(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	newTracking := Tracking{
		CargoID:   999, // Non-existent cargo
		Location:  "Port C",
		Status:    StatusDelivered,
		Timestamp: time.Now().UTC(),
	}

	created, err := storage.Create(context.Background(), newTracking)
	assert.Error(t, err)
	assert.Equal(t, ErrCargoNotFound, err)
	assert.Nil(t, created)
}
