package event

import (
	"context"
	"path/filepath"
	"testing"
	"time"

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

func TestPostgresStorage_Save(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	storage := NewPostgresStorage(db)

	event := CargoStatusChanged{
		CargoID:   1,
		OldStatus: "Pending",
		NewStatus: "In Transit",
		Timestamp: time.Now(),
	}

	err := storage.Save(context.Background(), event)
	require.NoError(t, err)

	var saved CargoStatusChanged
	query := `SELECT id, cargo_id, old_status, new_status, timestamp, created_at FROM cargo_events WHERE cargo_id = $1 ORDER BY created_at DESC LIMIT 1`
	err = db.Get(&saved, query, 1)
	require.NoError(t, err)

	assert.NotEmpty(t, saved.ID)
	assert.Equal(t, event.CargoID, saved.CargoID)
	assert.Equal(t, event.OldStatus, saved.OldStatus)
	assert.Equal(t, event.NewStatus, saved.NewStatus)
	assert.WithinDuration(t, event.Timestamp, saved.Timestamp, time.Second)
	assert.NotZero(t, saved.CreatedAt)
}
