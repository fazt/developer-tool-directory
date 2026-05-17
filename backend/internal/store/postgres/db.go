package postgres

import (
	"context"

	"developer-tool-directory/backend/internal/store"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Stores struct {
	Tools       ToolStore
	Categories  CategoryStore
	Tags        TagStore
	Submissions SubmissionStore
}

func Open(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

func NewStores(db *pgxpool.Pool) store.Stores {
	return store.Stores{
		Tools:       ToolStore{db: db},
		Categories:  CategoryStore{db: db},
		Tags:        TagStore{db: db},
		Submissions: SubmissionStore{db: db},
	}
}
