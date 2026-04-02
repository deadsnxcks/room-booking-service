package postgresql

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(
	ctx context.Context,
	postgresURI string,
) (*Repository, error) {
	const op = "repository.postgresql.New"

	pool, err := pgxpool.New(ctx, postgresURI)

	if err != nil {
		return nil, fmt.Errorf("%s: failed connection %w", op, err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("%s: ping failed %w", op, err)
	}

	return &Repository{pool: pool}, nil
}

func (r *Repository) Close() {
	r.pool.Close()
}