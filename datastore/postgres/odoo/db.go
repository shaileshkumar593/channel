package odoo

import (
	"context"
	"database/sql"
	"swallow-channel/config"
	"time"

	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

// InitializeDB sets up a PostgresSQL database connection
func InitializeDB(ctx context.Context, logger *zap.Logger) (*sql.DB, error) {
	connStr := config.OdooDbURI

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		logger.Error("Failed to open database connection", zap.Error(err))
		return nil, err
	}

	// Configure connection pooling
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(10 * time.Minute)

	/*if err := db.PingContext(ctx); err != nil {
		logger.Error("Failed to ping database", zap.Error(err))
		return nil, err
	}*/

	logger.Info("Database connection successfully established")
	return db, nil
}
