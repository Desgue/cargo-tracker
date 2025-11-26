package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/defermenot/cargo-tracker/internal/cfg"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
)

func main() {
	var direction string
	var steps int
	flag.StringVar(&direction, "direction", "up", "Migration direction: up, down, or version")
	flag.IntVar(&steps, "steps", 0, "Number of migration steps (0 for all)")
	flag.Parse()

	config := cfg.LoadConfig()

	db, err := sql.Open("postgres", config.DatabaseDSN)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatalf("Failed to create postgres driver: %v", err)
	}

	migrationsPath := "file://migrations"
	if mp := os.Getenv("MIGRATIONS_PATH"); mp != "" {
		migrationsPath = mp
	}

	m, err := migrate.NewWithDatabaseInstance(
		migrationsPath,
		"postgres",
		driver,
	)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}

	switch direction {
	case "up":
		if steps > 0 {
			if err := m.Steps(steps); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Failed to apply migrations: %v", err)
			}
			fmt.Printf("Successfully applied %d migration(s) up\n", steps)
		} else {
			if err := m.Up(); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Failed to apply migrations: %v", err)
			}
			fmt.Println("Successfully applied all migrations up")
		}

	case "down":
		if steps > 0 {
			if err := m.Steps(-steps); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Failed to rollback migrations: %v", err)
			}
			fmt.Printf("Successfully rolled back %d migration(s)\n", steps)
		} else {
			if err := m.Down(); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Failed to rollback migrations: %v", err)
			}
			fmt.Println("Successfully rolled back all migrations")
		}

	default:
		log.Fatalf("Invalid direction: %s. Use 'up' or 'down'", direction)
	}

	version, dirty, err := m.Version()
	if err != nil && err != migrate.ErrNilVersion {
		log.Printf("Warning: Failed to get migration version: %v", err)
	} else if err == migrate.ErrNilVersion {
		fmt.Println("Database is at initial state (no migrations applied)")
	} else {
		status := "clean"
		if dirty {
			status = "dirty"
		}
		fmt.Printf("Current migration version: %d (status: %s)\n", version, status)
	}
}
