package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	"developer-tool-directory/backend/internal/store"
)

func TestHealth(t *testing.T) {
	router := testRouter(testStores())

	res := performRequest(router, nethttp.MethodGet, "/health", nil)
	defer res.Body.Close()

	if res.StatusCode != nethttp.StatusOK {
		t.Fatalf("expected status %d, got %d", nethttp.StatusOK, res.StatusCode)
	}

	var payload map[string]string
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload["status"] != "ok" {
		t.Fatalf("expected ok status, got %q", payload["status"])
	}
}

func TestSwaggerDocs(t *testing.T) {
	router := testRouter(testStores())

	docsRes := performRequest(router, nethttp.MethodGet, "/docs", nil)
	defer docsRes.Body.Close()
	if docsRes.StatusCode != nethttp.StatusOK {
		t.Fatalf("expected docs status %d, got %d", nethttp.StatusOK, docsRes.StatusCode)
	}
	if docsRes.Header.Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("unexpected docs content type %q", docsRes.Header.Get("Content-Type"))
	}

	specRes := performRequest(router, nethttp.MethodGet, "/openapi.yaml", nil)
	defer specRes.Body.Close()
	if specRes.StatusCode != nethttp.StatusOK {
		t.Fatalf("expected spec status %d, got %d", nethttp.StatusOK, specRes.StatusCode)
	}
	if specRes.Header.Get("Content-Type") != "application/yaml; charset=utf-8" {
		t.Fatalf("unexpected spec content type %q", specRes.Header.Get("Content-Type"))
	}
}

func TestListToolsPassesFilters(t *testing.T) {
	stores := testStores()
	router := testRouter(stores)

	res := performRequest(router, nethttp.MethodGet, "/api/tools?category=frontend&pricing=open_source&platform=web&tag=typescript&q=astro", nil)
	defer res.Body.Close()

	if res.StatusCode != nethttp.StatusOK {
		t.Fatalf("expected status %d, got %d", nethttp.StatusOK, res.StatusCode)
	}
	expected := store.ToolFilters{
		CategorySlug: "frontend",
		PricingType:  "open_source",
		Platform:     "web",
		Tag:          "typescript",
		Query:        "astro",
	}
	if stores.tools.lastFilters != expected {
		t.Fatalf("expected filters %+v, got %+v", expected, stores.tools.lastFilters)
	}
}

func TestGetToolNotFound(t *testing.T) {
	stores := testStores()
	stores.tools.getErr = store.ErrNotFound
	router := testRouter(stores)

	res := performRequest(router, nethttp.MethodGet, "/api/tools/missing", nil)
	defer res.Body.Close()

	if res.StatusCode != nethttp.StatusNotFound {
		t.Fatalf("expected status %d, got %d", nethttp.StatusNotFound, res.StatusCode)
	}
}

func TestCreateSubmission(t *testing.T) {
	stores := testStores()
	router := testRouter(stores)

	body := []byte(`{"name":"Astro","websiteUrl":"https://astro.build","description":"Static site framework","suggestedTags":["frontend"]}`)
	res := performRequest(router, nethttp.MethodPost, "/api/submissions", body)
	defer res.Body.Close()

	if res.StatusCode != nethttp.StatusCreated {
		t.Fatalf("expected status %d, got %d", nethttp.StatusCreated, res.StatusCode)
	}
	if stores.submissions.created.Name != "Astro" {
		t.Fatalf("expected submission to be created, got %+v", stores.submissions.created)
	}
}

func TestCreateSubmissionValidation(t *testing.T) {
	router := testRouter(testStores())

	res := performRequest(router, nethttp.MethodPost, "/api/submissions", []byte(`{"name":"Astro"}`))
	defer res.Body.Close()

	if res.StatusCode != nethttp.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", nethttp.StatusBadRequest, res.StatusCode)
	}
}

func testRouter(stores fakeStores) nethttp.Handler {
	return NewRouter(RouterConfig{
		Stores: store.Stores{
			Tools:       stores.tools,
			Categories:  stores.categories,
			Tags:        stores.tags,
			Submissions: stores.submissions,
		},
		Logger: slog.Default(),
	})
}

func performRequest(handler nethttp.Handler, method, path string, body []byte) *nethttp.Response {
	var requestBody *bytes.Reader
	if body == nil {
		requestBody = bytes.NewReader([]byte{})
	} else {
		requestBody = bytes.NewReader(body)
	}

	req := httptest.NewRequest(method, path, requestBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Result()
}

type fakeStores struct {
	tools       *fakeToolStore
	categories  *fakeCategoryStore
	tags        *fakeTagStore
	submissions *fakeSubmissionStore
}

func testStores() fakeStores {
	now := time.Date(2026, 5, 16, 0, 0, 0, 0, time.UTC)
	category := store.Category{
		ID:          1,
		Name:        "Frontend",
		Slug:        "frontend",
		Description: "Frontend tools",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	tag := store.Tag{
		ID:        1,
		Name:      "TypeScript",
		Slug:      "typescript",
		CreatedAt: now,
		UpdatedAt: now,
	}
	tool := store.Tool{
		ID:               1,
		Name:             "Astro",
		Slug:             "astro",
		ShortDescription: "Static site framework",
		LongDescription:  "Build fast content sites.",
		WebsiteURL:       "https://astro.build",
		PricingType:      "open_source",
		Platform:         "web",
		IsOpenSource:     true,
		Category:         category,
		Tags:             []store.Tag{tag},
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	return fakeStores{
		tools:       &fakeToolStore{tools: []store.Tool{tool}, tool: tool},
		categories:  &fakeCategoryStore{categories: []store.Category{category}},
		tags:        &fakeTagStore{tags: []store.Tag{tag}},
		submissions: &fakeSubmissionStore{now: now},
	}
}

type fakeToolStore struct {
	tools       []store.Tool
	tool        store.Tool
	lastFilters store.ToolFilters
	listErr     error
	getErr      error
}

func (s *fakeToolStore) List(ctx context.Context, filters store.ToolFilters) ([]store.Tool, error) {
	s.lastFilters = filters
	if s.listErr != nil {
		return nil, s.listErr
	}
	return s.tools, nil
}

func (s *fakeToolStore) GetBySlug(ctx context.Context, slug string) (store.Tool, error) {
	if s.getErr != nil {
		return store.Tool{}, s.getErr
	}
	if slug != s.tool.Slug {
		return store.Tool{}, store.ErrNotFound
	}
	return s.tool, nil
}

type fakeCategoryStore struct {
	categories []store.Category
	err        error
}

func (s *fakeCategoryStore) List(ctx context.Context) ([]store.Category, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.categories, nil
}

type fakeTagStore struct {
	tags []store.Tag
	err  error
}

func (s *fakeTagStore) List(ctx context.Context) ([]store.Tag, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.tags, nil
}

type fakeSubmissionStore struct {
	created store.CreateSubmissionInput
	now     time.Time
	err     error
}

func (s *fakeSubmissionStore) Create(ctx context.Context, input store.CreateSubmissionInput) (store.Submission, error) {
	s.created = input
	if s.err != nil {
		return store.Submission{}, s.err
	}
	if input.Name == "error" {
		return store.Submission{}, errors.New("create submission")
	}

	return store.Submission{
		ID:            1,
		Name:          input.Name,
		WebsiteURL:    input.WebsiteURL,
		Description:   input.Description,
		SuggestedTags: input.SuggestedTags,
		Status:        "pending",
		CreatedAt:     s.now,
		UpdatedAt:     s.now,
	}, nil
}
