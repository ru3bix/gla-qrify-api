package utils

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
)

// RunMigrations runs database migrations using golang-migrate
func RunMigrations(databaseURL string) error {
	// Parse and modify the database URL to handle SSL settings
	migrationURL, err := prepareDatabaseURLForMigration(databaseURL)
	if err != nil {
		return fmt.Errorf("failed to prepare database URL: %w", err)
	}

	// Connect to database using database/sql for migrations
	db, err := sql.Open("postgres", migrationURL)
	if err != nil {
		return fmt.Errorf("failed to connect to database for migrations: %w", err)
	}
	defer db.Close()

	// Create postgres driver instance
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("failed to create postgres driver: %w", err)
	}

	// Create migrate instance
	m, err := migrate.NewWithDatabaseInstance(
		"file://models/migrations",
		"postgres",
		driver,
	)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	// Run migrations
	err = m.Up()
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	if err == migrate.ErrNoChange {
		log.Println("No new migrations to apply")
	} else {
		log.Println("Migrations applied successfully")
	}

	return nil
}

// prepareDatabaseURLForMigration ensures the database URL has proper SSL settings for migrations
func prepareDatabaseURLForMigration(databaseURL string) (string, error) {
	// Parse the URL
	u, err := url.Parse(databaseURL)
	if err != nil {
		return "", err
	}

	// Get existing query parameters
	query := u.Query()

	// If no sslmode is set, add sslmode=disable for local development
	if !query.Has("sslmode") {
		query.Set("sslmode", "disable")
	}

	// Update the URL with the new query parameters
	u.RawQuery = query.Encode()

	return u.String(), nil
}
