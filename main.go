package main

import (
	"bytes"
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

//go:embed templates/*.html static/*
var assets embed.FS

type workshop struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Duration    string `json:"duration"`
	Description string `json:"description"`
}

type pageData struct {
	Title     string
	Query     string
	Workshops []workshop
	Workshop  workshop
}

func newRouter(store workshopStore) http.Handler {
	pages := make(map[string]*template.Template)
	for _, page := range []string{"home", "detail", "not-found"} {
		pages[page] = template.Must(template.ParseFS(assets, "templates/layout.html", "templates/"+page+".html"))
	}
	render := func(w http.ResponseWriter, status int, page string, data pageData) {
		var body bytes.Buffer
		if err := pages[page].ExecuteTemplate(&body, "layout", data); err != nil {
			log.Printf("render: %v", err)
			http.Error(w, "Unable to render page", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(status)
		_, _ = body.WriteTo(w)
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			next.ServeHTTP(w, req)
		})
	})
	static, err := fs.Sub(assets, "static")
	if err != nil {
		panic(err)
	}
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		query := strings.TrimSpace(req.URL.Query().Get("q"))
		ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
		defer cancel()
		matches, err := store.List(ctx, query)
		if err != nil {
			http.Error(w, "Catalogue temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		render(w, http.StatusOK, "home", pageData{Title: "Workshops", Query: query, Workshops: matches})
	})
	r.Get("/workshops/{slug}", func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
		defer cancel()
		item, err := store.Find(ctx, chi.URLParam(req, "slug"))
		if err == nil {
			render(w, http.StatusOK, "detail", pageData{Title: item.Title, Workshop: item})
			return
		}
		if !errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Catalogue temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		render(w, http.StatusNotFound, "not-found", pageData{Title: "Page not found"})
	})
	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		render(w, http.StatusNotFound, "not-found", pageData{Title: "Page not found"})
	})
	return r
}

// listenAddress supports buildpack PORT conventions and Kubernetes pod networking.
// ADDR remains available as an explicit override, including for local-only use.
func listenAddress() string {
	if addr := os.Getenv("ADDR"); addr != "" {
		return addr
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return ":" + port
}

func main() {
	db, err := openDatabase()
	if err != nil {
		// Do not print connection strings, credentials, or certificate contents.
		log.Fatal("Unable to configure MySQL; check DB_* and the supplied CA certificate")
	}
	defer db.Close()
	addr := listenAddress()
	server := &http.Server{Addr: addr, Handler: newRouter(mysqlWorkshopStore{db: db}), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Fieldnotes listening on http://%s", addr)
	log.Fatal(server.ListenAndServe())
}
