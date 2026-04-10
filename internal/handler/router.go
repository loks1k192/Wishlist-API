package handler

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/wishlist/api/internal/httpx"
	"github.com/wishlist/api/internal/token"
)

// Router wires all HTTP routes: auth + owner CRUD + public + docs + frontend.
type Router struct {
	Auth     *AuthHandler
	Wishlist *WishlistHandler
	Public   *PublicHandler
	Token    *token.Manager
	WebFS    fs.FS
	OpenAPI  []byte
}

// Build returns the *chi.Mux with all routes and middleware attached.
func (r *Router) Build() http.Handler {
	mux := chi.NewRouter()

	mux.Use(middleware.RequestID)
	mux.Use(middleware.RealIP)
	mux.Use(httpx.RequestLogger)
	mux.Use(httpx.Recoverer)
	mux.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	mux.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// OpenAPI & Swagger UI
	if r.OpenAPI != nil {
		mux.Get("/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
			_, _ = w.Write(r.OpenAPI)
		})
		mux.Get("/docs", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(swaggerUIHTML))
		})
	}

	mux.Route("/api/v1", func(api chi.Router) {
		// ---- auth ----
		api.Post("/auth/register", r.Auth.Register)
		api.Post("/auth/login", r.Auth.Login)

		// ---- public ----
		api.Get("/public/wishlists/{token}", r.Public.GetByToken)
		api.Post("/public/wishlists/{token}/items/{itemID}/reserve", r.Public.Reserve)

		// ---- authenticated ----
		api.Group(func(priv chi.Router) {
			priv.Use(httpx.Authenticator(r.Token))

			priv.Post("/wishlists", r.Wishlist.Create)
			priv.Get("/wishlists", r.Wishlist.List)
			priv.Get("/wishlists/{id}", r.Wishlist.Get)
			priv.Put("/wishlists/{id}", r.Wishlist.Update)
			priv.Delete("/wishlists/{id}", r.Wishlist.Delete)

			priv.Post("/wishlists/{id}/items", r.Wishlist.CreateItem)
			priv.Put("/wishlists/{id}/items/{itemID}", r.Wishlist.UpdateItem)
			priv.Delete("/wishlists/{id}/items/{itemID}", r.Wishlist.DeleteItem)
		})
	})

	// Static frontend at "/" — serves the SPA from the embedded web FS.
	if r.WebFS != nil {
		fileServer := http.FileServer(http.FS(r.WebFS))
		mux.Get("/*", func(w http.ResponseWriter, req *http.Request) {
			// For any path that is not an existing file, serve index.html (SPA fallback).
			path := strings.TrimPrefix(req.URL.Path, "/")
			if path == "" {
				path = "index.html"
			}
			if _, err := fs.Stat(r.WebFS, path); err != nil {
				req2 := req.Clone(req.Context())
				req2.URL.Path = "/index.html"
				fileServer.ServeHTTP(w, req2)
				return
			}
			fileServer.ServeHTTP(w, req)
		})
	}

	return mux
}

// swaggerUIHTML is a minimal Swagger UI loader that fetches /openapi.yaml.
const swaggerUIHTML = `<!doctype html>
<html>
<head>
<meta charset="utf-8">
<title>Wishlist API — Docs</title>
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
<div id="swagger"></div>
<script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script>
window.onload = function() {
  window.ui = SwaggerUIBundle({ url: '/openapi.yaml', dom_id: '#swagger' });
};
</script>
</body>
</html>`
