package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// https://github.com/jackc/pgx/wiki/Getting-started-with-pgx#initializing-a-project
// https://pkg.go.dev/github.com/jackc/pgx#section-readme
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	dbpool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	return dbpool, nil
}
