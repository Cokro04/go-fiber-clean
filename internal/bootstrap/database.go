package bootstrap

import (
	"context"
	"fmt"
	"os"

	"go-fiber-clean/pkg/db"
	"go-fiber-clean/pkg/transactor"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Database struct {
	Pool       *pgxpool.Pool
	DBGetter   transactor.DBGetter
	Transactor *transactor.Transactor
}

func NewDatabase(ctx context.Context, log *zap.Logger) (*Database, error) {
	if os.Getenv("DB_HOST") == "" {
		return nil, fmt.Errorf("DB_HOST is required - set database connection in .env")
	}

	connStr := fmt.Sprintf(
		"user=%s password=%s host=%s port=%s dbname=%s sslmode=%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		getEnv("DB_PORT", "5432"),
		os.Getenv("DB_NAME"),
		getEnv("DB_SSLMODE", "disable"),
	)

	pool, err := db.NewPsqlConnection(ctx, connStr)
	if err != nil {
		return nil, err
	}

	trans, dbGetter := transactor.NewTransactorFromPool(log, pool)

	return &Database{
		Pool:       pool,
		DBGetter:   dbGetter,
		Transactor: trans,
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
