package http

import (
	"encoding/json"
	"errors"
	nethttp "net/http"
	"strings"

	"developer-tool-directory/backend/internal/store"

	"github.com/go-chi/chi/v5"
)

type Handlers struct {
	stores store.Stores
}

func NewHandlers(stores store.Stores) Handlers {
	return Handlers{stores: stores}
}

func (h Handlers) Health(w nethttp.ResponseWriter, r *nethttp.Request) {
	writeJSON(w, nethttp.StatusOK, map[string]string{"status": "ok"})
}

func (h Handlers) ListTools(w nethttp.ResponseWriter, r *nethttp.Request) {
	filters := store.ToolFilters{
		CategorySlug: strings.TrimSpace(r.URL.Query().Get("category")),
		PricingType:  strings.TrimSpace(r.URL.Query().Get("pricing")),
		Platform:     strings.TrimSpace(r.URL.Query().Get("platform")),
		Tag:          strings.TrimSpace(r.URL.Query().Get("tag")),
		Query:        strings.TrimSpace(r.URL.Query().Get("q")),
	}

	tools, err := h.stores.Tools.List(r.Context(), filters)
	if err != nil {
		writeError(w, nethttp.StatusInternalServerError, "could not list tools")
		return
	}

	writeJSON(w, nethttp.StatusOK, tools)
}

func (h Handlers) GetTool(w nethttp.ResponseWriter, r *nethttp.Request) {
	tool, err := h.stores.Tools.GetBySlug(r.Context(), chi.URLParam(r, "slug"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, nethttp.StatusNotFound, "tool not found")
		return
	}
	if err != nil {
		writeError(w, nethttp.StatusInternalServerError, "could not get tool")
		return
	}

	writeJSON(w, nethttp.StatusOK, tool)
}

func (h Handlers) ListToolsByCategory(w nethttp.ResponseWriter, r *nethttp.Request) {
	filters := store.ToolFilters{CategorySlug: chi.URLParam(r, "slug")}
	tools, err := h.stores.Tools.List(r.Context(), filters)
	if err != nil {
		writeError(w, nethttp.StatusInternalServerError, "could not list tools")
		return
	}

	writeJSON(w, nethttp.StatusOK, tools)
}

func (h Handlers) SearchTools(w nethttp.ResponseWriter, r *nethttp.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	tools, err := h.stores.Tools.List(r.Context(), store.ToolFilters{Query: query})
	if err != nil {
		writeError(w, nethttp.StatusInternalServerError, "could not search tools")
		return
	}

	writeJSON(w, nethttp.StatusOK, tools)
}

func (h Handlers) ListCategories(w nethttp.ResponseWriter, r *nethttp.Request) {
	categories, err := h.stores.Categories.List(r.Context())
	if err != nil {
		writeError(w, nethttp.StatusInternalServerError, "could not list categories")
		return
	}

	writeJSON(w, nethttp.StatusOK, categories)
}

func (h Handlers) ListTags(w nethttp.ResponseWriter, r *nethttp.Request) {
	tags, err := h.stores.Tags.List(r.Context())
	if err != nil {
		writeError(w, nethttp.StatusInternalServerError, "could not list tags")
		return
	}

	writeJSON(w, nethttp.StatusOK, tags)
}

func (h Handlers) CreateSubmission(w nethttp.ResponseWriter, r *nethttp.Request) {
	var input store.CreateSubmissionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, nethttp.StatusBadRequest, "invalid JSON body")
		return
	}

	input.Name = strings.TrimSpace(input.Name)
	input.WebsiteURL = strings.TrimSpace(input.WebsiteURL)
	input.Description = strings.TrimSpace(input.Description)

	if input.Name == "" || input.WebsiteURL == "" || input.Description == "" {
		writeError(w, nethttp.StatusBadRequest, "name, websiteUrl and description are required")
		return
	}

	submission, err := h.stores.Submissions.Create(r.Context(), input)
	if err != nil {
		writeError(w, nethttp.StatusInternalServerError, "could not create submission")
		return
	}

	writeJSON(w, nethttp.StatusCreated, submission)
}

func writeJSON(w nethttp.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w nethttp.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
