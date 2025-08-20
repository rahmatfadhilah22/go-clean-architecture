package infrastructure

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	Pool *pgxpool.Pool
}

func NewDatabase(dsn string) *Database {
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	return &Database{Pool: pool}
}

func (db *Database) Close() {
	db.Pool.Close()
}
