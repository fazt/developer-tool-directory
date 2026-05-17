package store

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type Stores struct {
	Tools       ToolStore
	Categories  CategoryStore
	Tags        TagStore
	Submissions SubmissionStore
}

type ToolStore interface {
	List(ctx context.Context, filters ToolFilters) ([]Tool, error)
	GetBySlug(ctx context.Context, slug string) (Tool, error)
}

type CategoryStore interface {
	List(ctx context.Context) ([]Category, error)
}

type TagStore interface {
	List(ctx context.Context) ([]Tag, error)
}

type SubmissionStore interface {
	Create(ctx context.Context, input CreateSubmissionInput) (Submission, error)
}

type ToolFilters struct {
	CategorySlug string
	PricingType  string
	Platform     string
	Tag          string
	Query        string
}

type Tool struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Slug             string    `json:"slug"`
	ShortDescription string    `json:"shortDescription"`
	LongDescription  string    `json:"longDescription"`
	WebsiteURL       string    `json:"websiteUrl"`
	GitHubURL        string    `json:"githubUrl,omitempty"`
	DocsURL          string    `json:"docsUrl,omitempty"`
	LogoURL          string    `json:"logoUrl,omitempty"`
	PricingType      string    `json:"pricingType"`
	Platform         string    `json:"platform"`
	IsOpenSource     bool      `json:"isOpenSource"`
	Category         Category  `json:"category"`
	Tags             []Tag     `json:"tags"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type Category struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Tag struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type CreateSubmissionInput struct {
	Name              string   `json:"name"`
	WebsiteURL        string   `json:"websiteUrl"`
	Description       string   `json:"description"`
	GitHubURL         string   `json:"githubUrl"`
	DocsURL           string   `json:"docsUrl"`
	PricingType       string   `json:"pricingType"`
	SuggestedCategory string   `json:"suggestedCategory"`
	SuggestedTags     []string `json:"suggestedTags"`
}

type Submission struct {
	ID                int64     `json:"id"`
	Name              string    `json:"name"`
	WebsiteURL        string    `json:"websiteUrl"`
	Description       string    `json:"description"`
	GitHubURL         string    `json:"githubUrl,omitempty"`
	DocsURL           string    `json:"docsUrl,omitempty"`
	PricingType       string    `json:"pricingType,omitempty"`
	SuggestedCategory string    `json:"suggestedCategory,omitempty"`
	SuggestedTags     []string  `json:"suggestedTags,omitempty"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}
