package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
)

//go:embed frontend/dist/*
var frontendFS embed.FS

func buildMux(db *DB, shortHost string, staticFS fs.FS) http.Handler {
	redirectHandler := NewRedirectHandler(db)
	apiHandler := NewAPIHandler(db)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == shortHost {
			redirectHandler.ServeHTTP(w, r)
			return
		}

		// Dashboard domain: API or static files
		if len(r.URL.Path) >= 4 && r.URL.Path[:4] == "/api" {
			apiHandler.ServeHTTP(w, r)
			return
		}

		if staticFS != nil {
			// Try to serve a static file; fall back to index.html for SPA routing
			filePath := r.URL.Path[1:] // strip leading /
			if filePath == "" {
				filePath = "index.html"
			}
			if _, err := fs.Stat(staticFS, filePath); err == nil {
				http.FileServerFS(staticFS).ServeHTTP(w, r)
				return
			}
			// SPA fallback: serve index.html
			r.URL.Path = "/"
			http.FileServerFS(staticFS).ServeHTTP(w, r)
			return
		}

		http.NotFound(w, r)
	})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./camble.db"
	}
	shortHost := os.Getenv("SHORT_HOST")
	if shortHost == "" {
		shortHost = "camble.io"
	}

	db, err := NewDB(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	var staticFS fs.FS
	sub, err := fs.Sub(frontendFS, "frontend/dist")
	if err != nil {
		log.Printf("warning: no embedded frontend found, serving API only: %v", err)
	} else {
		staticFS = sub
	}

	mux := buildMux(db, shortHost, staticFS)

	log.Printf("starting server on :%s (short domain: %s)", port, shortHost)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
