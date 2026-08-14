package main

import (
	"log"
	"net/http"
	"os"

	"github.com/rama-kairi/go-svelte-embedded/frontend"
	"github.com/rama-kairi/go-svelte-embedded/internal/api"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	r := chi.NewRouter()

	// Add middleware (must be defined before routes)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	// API routes
	apiHandler := api.NewHandler()
	r.Route("/api", func(r chi.Router) {
		r.Mount("/", http.StripPrefix("/api", apiHandler))
	})

	// Frontend routes - serve embedded SvelteKit with SPA fallback
	// This catch-all route handles all non-API requests
	r.NotFound(frontend.SPAFileHandler())

	log.Printf("Server starting on port %s", port)
	log.Printf("API available at http://localhost:%s/api", port)
	log.Printf("Frontend available at http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
