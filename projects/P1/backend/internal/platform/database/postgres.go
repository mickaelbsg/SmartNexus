
package database

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/SmartNexus/smartnexus-core/backend/internal/config"
	_ "github.com/lib/pq" // PostgreSQL driver
)

// OpenDB opens a database connection
func OpenDB(cfg *config.Config) (*sql.DB, error) {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User, cfg.Database.Password, cfg.Database.Name)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to the database: %w", err)
	}

	log.Println("Database connection established successfully.")
	return db, nil
}
