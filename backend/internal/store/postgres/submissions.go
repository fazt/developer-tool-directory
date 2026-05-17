package postgres

import (
	"context"

	"developer-tool-directory/backend/internal/store"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SubmissionStore struct {
	db *pgxpool.Pool
}

func (s SubmissionStore) Create(ctx context.Context, input store.CreateSubmissionInput) (store.Submission, error) {
	var submission store.Submission

	err := s.db.QueryRow(ctx, `
		INSERT INTO submissions (
			name,
			website_url,
			description,
			github_url,
			docs_url,
			pricing_type,
			suggested_category,
			suggested_tags
		)
		VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''), $8)
		RETURNING
			id,
			name,
			website_url,
			description,
			COALESCE(github_url, ''),
			COALESCE(docs_url, ''),
			COALESCE(pricing_type, ''),
			COALESCE(suggested_category, ''),
			suggested_tags,
			status,
			created_at,
			updated_at
	`,
		input.Name,
		input.WebsiteURL,
		input.Description,
		input.GitHubURL,
		input.DocsURL,
		input.PricingType,
		input.SuggestedCategory,
		input.SuggestedTags,
	).Scan(
		&submission.ID,
		&submission.Name,
		&submission.WebsiteURL,
		&submission.Description,
		&submission.GitHubURL,
		&submission.DocsURL,
		&submission.PricingType,
		&submission.SuggestedCategory,
		&submission.SuggestedTags,
		&submission.Status,
		&submission.CreatedAt,
		&submission.UpdatedAt,
	)
	if err != nil {
		return store.Submission{}, err
	}

	return submission, nil
}
