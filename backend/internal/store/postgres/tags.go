package postgres

import (
	"context"

	"developer-tool-directory/backend/internal/store"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TagStore struct {
	db *pgxpool.Pool
}

func (s TagStore) List(ctx context.Context) ([]store.Tag, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, name, slug, created_at, updated_at
		FROM tags
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]store.Tag, 0)
	for rows.Next() {
		var tag store.Tag
		if err := rows.Scan(&tag.ID, &tag.Name, &tag.Slug, &tag.CreatedAt, &tag.UpdatedAt); err != nil {
			return nil, err
		}

		tags = append(tags, tag)
	}

	return tags, rows.Err()
}
