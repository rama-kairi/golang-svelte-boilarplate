package frontend

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:generate bun run build
//go:embed build/*
var files embed.FS

// GetFiles returns the embedded filesystem for testing/debugging
func GetFiles() embed.FS {
	return files
}

// GetFileSystem returns an http.FileSystem for serving the embedded frontend.
// This extracts the build directory from the embedded filesystem.
func GetFileSystem() http.FileSystem {
	fsys, err := fs.Sub(files, "build")
	if err != nil {
		panic(err)
	}
	return http.FS(fsys)
}

// SPAFileHandler serves static files and handles fallback for SPA routing.
// Inspired by https://github.com/mateo08c/GinSvelteEmbed
// This handler:
// 1. Checks if the requested file exists in the embedded filesystem
// 2. If it exists, serves it directly using http.FileServer
// 3. If it doesn't exist (and it's not an API route), serves index.html for SPA routing
func SPAFileHandler() http.HandlerFunc {
	httpFS := GetFileSystem()
	fileServer := http.FileServer(httpFS)

	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// Remove leading slash for file system lookup
		filePath := strings.TrimPrefix(path, "/")

		// Handle root path - serve index.html directly
		if filePath == "" {
			filePath = "index.html"
		}

		// Try to open the file to check if it exists
		if file, err := httpFS.Open(filePath); err == nil {
			// File exists, serve it directly
			file.Close()
			fileServer.ServeHTTP(w, r)
			return
		}

		// File doesn't exist - check if it's a static asset (has extension)
		// If it's a static asset, return 404. Otherwise, serve index.html for SPA routing
		if strings.Contains(filePath, ".") && !strings.HasSuffix(filePath, ".html") {
			// Static asset not found, return 404
			http.NotFound(w, r)
			return
		}

		// This looks like a route - serve index.html for client-side routing
		// Store original path and restore it after serving
		originalPath := r.URL.Path
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
		r.URL.Path = originalPath // Restore the original path
	}
}
