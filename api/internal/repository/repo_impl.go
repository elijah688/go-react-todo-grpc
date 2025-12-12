package repository

import (
	"api/internal/config"
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
)

type ToDoRepo struct {
	pool *pgxpool.Pool
}

func New(
	ctx context.Context,
	cfg *config.Config,
) (*ToDoRepo, error) {
	pgConfig, err := pgxpool.ParseConfig(fmt.Sprintf("postgresql://%s@%s:%s/%s", cfg.User, cfg.Host, cfg.Port, cfg.DbName))
	pgConfig.ConnConfig.Password = cfg.Pass
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.ConnectConfig(ctx, pgConfig)
	if err != nil {
		return nil, err
	}

	return &ToDoRepo{pool}, nil
}

func (db *ToDoRepo) Close() {
	db.pool.Close()
}

func (db *ToDoRepo) Ping(ctx context.Context) error {
	return db.pool.Ping(ctx)
}
