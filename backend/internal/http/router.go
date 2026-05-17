package http

import (
	"log/slog"
	nethttp "net/http"
	"time"

	"developer-tool-directory/backend/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type RouterConfig struct {
	Stores store.Stores
	Logger *slog.Logger
}

func NewRouter(cfg RouterConfig) nethttp.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(cors)

	handlers := NewHandlers(cfg.Stores)

	r.Get("/health", handlers.Health)
	r.Get("/docs", SwaggerUI)
	r.Get("/openapi.yaml", OpenAPISpec)

	r.Route("/api", func(r chi.Router) {
		r.Get("/tools", handlers.ListTools)
		r.Get("/tools/{slug}", handlers.GetTool)
		r.Get("/categories", handlers.ListCategories)
		r.Get("/categories/{slug}/tools", handlers.ListToolsByCategory)
		r.Get("/tags", handlers.ListTags)
		r.Get("/search", handlers.SearchTools)
		r.Post("/submissions", handlers.CreateSubmission)
	})

	return r
}

func cors(next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == nethttp.MethodOptions {
			w.WriteHeader(nethttp.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
