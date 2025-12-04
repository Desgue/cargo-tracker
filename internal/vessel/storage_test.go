package vessel

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/defermenot/cargo-tracker/internal/pagination"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestToVessel(t *testing.T) {
	id := uuid.New()
	model := Model{
		ID:              id,
		Name:            "Vessel 1",
		Capacity:        100,
		CurrentLocation: "Port A",
	}

	expected := Vessel{
		ID:              id.String(),
		Name:            "Vessel 1",
		Capacity:        100,
		CurrentLocation: "Port A",
	}

	actual := model.ToVessel()

	assert.Equal(t, expected, actual)
}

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

	assert.Equal(t, "11111111-1111-1111-1111-111111111111", result.Data[0].ID)
	assert.Equal(t, "Test Vessel 1", result.Data[0].Name)
	assert.Equal(t, 1000, result.Data[0].Capacity)
	assert.Equal(t, "Port A", result.Data[0].CurrentLocation)

	assert.Equal(t, "22222222-2222-2222-2222-222222222222", result.Data[1].ID)
	assert.Equal(t, "Test Vessel 2", result.Data[1].Name)
	assert.Equal(t, 2000, result.Data[1].Capacity)
	assert.Equal(t, "Port B", result.Data[1].CurrentLocation)

	assert.Equal(t, "33333333-3333-3333-3333-333333333333", result.Data[2].ID)
	assert.Equal(t, "Test Vessel 3", result.Data[2].Name)
	assert.Equal(t, 1500, result.Data[2].Capacity)
	assert.Equal(t, "Harbor C", result.Data[2].CurrentLocation)
}

func TestPostgresStorage_GetByID(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	vessel, err := storage.GetByID(context.Background(), "22222222-2222-2222-2222-222222222222")
	require.NoError(t, err)
	assert.NotNil(t, vessel)
	assert.Equal(t, "22222222-2222-2222-2222-222222222222", vessel.ID)
	assert.Equal(t, "Test Vessel 2", vessel.Name)
	assert.Equal(t, 2000, vessel.Capacity)
	assert.Equal(t, "Port B", vessel.CurrentLocation)
}

func TestPostgresStorage_GetByID_NotFound(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	vessel, err := storage.GetByID(context.Background(), "99999999-9999-9999-9999-999999999999")
	assert.Error(t, err)
	assert.Equal(t, ErrVesselNotFound, err)
	assert.Nil(t, vessel)
}

func TestPostgresStorage_Create(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	newVessel := Vessel{
		Name:            "New Test Vessel",
		Capacity:        5000,
		CurrentLocation: "Port D",
	}

	created, err := storage.Create(context.Background(), newVessel)
	require.NoError(t, err)
	assert.NotNil(t, created)
	assert.NotEmpty(t, created.ID)
	assert.Equal(t, newVessel.Name, created.Name)
	assert.Equal(t, newVessel.Capacity, created.Capacity)
	assert.Equal(t, newVessel.CurrentLocation, created.CurrentLocation)

	// Verify the UUID is valid
	_, err = uuid.Parse(created.ID)
	assert.NoError(t, err)

	// Verify it was actually saved
	fetched, err := storage.GetByID(context.Background(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, fetched.ID)
	assert.Equal(t, created.Name, fetched.Name)
}
