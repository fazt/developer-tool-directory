package postgres

import (
	"context"
	"strings"

	"developer-tool-directory/backend/internal/store"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ToolStore struct {
	db *pgxpool.Pool
}

func (s ToolStore) List(ctx context.Context, filters store.ToolFilters) ([]store.Tool, error) {
	query := `
		SELECT
			t.id,
			t.name,
			t.slug,
			t.short_description,
			t.long_description,
			t.website_url,
			COALESCE(t.github_url, ''),
			COALESCE(t.docs_url, ''),
			COALESCE(t.logo_url, ''),
			t.pricing_type,
			t.platform,
			t.is_open_source,
			t.created_at,
			t.updated_at,
			c.id,
			c.name,
			c.slug,
			c.description,
			c.created_at,
			c.updated_at
		FROM tools t
		JOIN categories c ON c.id = t.category_id
		WHERE t.status = 'published'
			AND ($1 = '' OR c.slug = $1)
			AND ($2 = '' OR t.pricing_type = $2)
			AND ($3 = '' OR t.platform = $3)
			AND ($4 = '' OR EXISTS (
				SELECT 1
				FROM tool_tags tt
				JOIN tags tag ON tag.id = tt.tag_id
				WHERE tt.tool_id = t.id AND tag.slug = $4
			))
			AND ($5 = '' OR (
				t.name ILIKE '%' || $5 || '%'
				OR t.short_description ILIKE '%' || $5 || '%'
				OR t.long_description ILIKE '%' || $5 || '%'
			))
		ORDER BY t.created_at DESC
		LIMIT 100
	`

	rows, err := s.db.Query(
		ctx,
		query,
		strings.TrimSpace(filters.CategorySlug),
		strings.TrimSpace(filters.PricingType),
		strings.TrimSpace(filters.Platform),
		strings.TrimSpace(filters.Tag),
		strings.TrimSpace(filters.Query),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tools, err := scanTools(rows)
	if err != nil {
		return nil, err
	}

	if err := s.attachTags(ctx, tools); err != nil {
		return nil, err
	}

	return tools, nil
}

func (s ToolStore) GetBySlug(ctx context.Context, slug string) (store.Tool, error) {
	query := `
		SELECT
			t.id,
			t.name,
			t.slug,
			t.short_description,
			t.long_description,
			t.website_url,
			COALESCE(t.github_url, ''),
			COALESCE(t.docs_url, ''),
			COALESCE(t.logo_url, ''),
			t.pricing_type,
			t.platform,
			t.is_open_source,
			t.created_at,
			t.updated_at,
			c.id,
			c.name,
			c.slug,
			c.description,
			c.created_at,
			c.updated_at
		FROM tools t
		JOIN categories c ON c.id = t.category_id
		WHERE t.status = 'published' AND t.slug = $1
	`

	rows, err := s.db.Query(ctx, query, slug)
	if err != nil {
		return store.Tool{}, err
	}
	defer rows.Close()

	tools, err := scanTools(rows)
	if err != nil {
		return store.Tool{}, err
	}
	if len(tools) == 0 {
		return store.Tool{}, store.ErrNotFound
	}

	if err := s.attachTags(ctx, tools); err != nil {
		return store.Tool{}, err
	}

	return tools[0], nil
}

func scanTools(rows pgx.Rows) ([]store.Tool, error) {
	tools := make([]store.Tool, 0)
	for rows.Next() {
		var tool store.Tool
		var category store.Category

		err := rows.Scan(
			&tool.ID,
			&tool.Name,
			&tool.Slug,
			&tool.ShortDescription,
			&tool.LongDescription,
			&tool.WebsiteURL,
			&tool.GitHubURL,
			&tool.DocsURL,
			&tool.LogoURL,
			&tool.PricingType,
			&tool.Platform,
			&tool.IsOpenSource,
			&tool.CreatedAt,
			&tool.UpdatedAt,
			&category.ID,
			&category.Name,
			&category.Slug,
			&category.Description,
			&category.CreatedAt,
			&category.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		tool.Category = category
		tool.Tags = []store.Tag{}
		tools = append(tools, tool)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tools, nil
}

func (s ToolStore) attachTags(ctx context.Context, tools []store.Tool) error {
	if len(tools) == 0 {
		return nil
	}

	ids := make([]int64, 0, len(tools))
	index := make(map[int64]int, len(tools))
	for i, tool := range tools {
		ids = append(ids, tool.ID)
		index[tool.ID] = i
	}

	rows, err := s.db.Query(ctx, `
		SELECT tt.tool_id, tag.id, tag.name, tag.slug, tag.created_at, tag.updated_at
		FROM tool_tags tt
		JOIN tags tag ON tag.id = tt.tag_id
		WHERE tt.tool_id = ANY($1)
		ORDER BY tag.name
	`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var toolID int64
		var tag store.Tag
		if err := rows.Scan(&toolID, &tag.ID, &tag.Name, &tag.Slug, &tag.CreatedAt, &tag.UpdatedAt); err != nil {
			return err
		}

		if toolIndex, ok := index[toolID]; ok {
			tools[toolIndex].Tags = append(tools[toolIndex].Tags, tag)
		}
	}

	return rows.Err()
}
