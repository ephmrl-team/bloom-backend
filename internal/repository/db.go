package repository

import (
	"fmt"
	"log"

	"github.com/ephmrl-team/bloom-backend/internal/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func InitDB(cfg *config.Config) *sqlx.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User,
		cfg.Database.Password, cfg.Database.DBName,
	)

	db, err := sqlx.Connect(cfg.Database.Driver, dsn)

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}

	db.SetMaxOpenConns(cfg.DatabaseMaxOpenConns())
	db.SetMaxIdleConns(cfg.DatabaseMaxIdleConns())
	db.SetConnMaxLifetime(cfg.DatabaseConnMaxLifetime())

	return db
}
