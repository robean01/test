package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	router := newRouter(testStore{})
	tests := []struct {
		name, path   string
		status       int
		want, absent string
	}{
		{"home", "/", 200, "Making space for good ideas", ""},
		{"filter", "/?q=DESIGN", 200, "Making space for good ideas", "Small stories, bigger impact"},
		{"empty", "/?q=unmatched", 200, "No workshops match", ""},
		{"escaped query", "/?q=%3Cscript%3Ealert(1)%3C%2Fscript%3E", 200, "&lt;script&gt;", "<script>"},
		{"detail", "/workshops/web-fundamentals", 200, "A friendlier introduction to the web", ""},
		{"missing workshop", "/workshops/missing", 404, "That page wandered off", ""},
		{"missing route", "/missing", 404, "That page wandered off", ""},
		{"health", "/health", 200, `"status":"ok"`, ""},
		{"style", "/static/style.css", 200, "box-sizing", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d", response.Code, tt.status)
			}
			body := response.Body.String()
			if !strings.Contains(body, tt.want) {
				t.Errorf("missing %q", tt.want)
			}
			if tt.absent != "" && strings.Contains(body, tt.absent) {
				t.Errorf("unexpected %q", tt.absent)
			}
			if response.Header().Get("Set-Cookie") != "" {
				t.Error("unexpected cookie")
			}
		})
	}
}

func TestCatalogueRejectsWrites(t *testing.T) {
	response := httptest.NewRecorder()
	newRouter(testStore{}).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader("title=changed")))
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", response.Code)
	}
}

func TestListenAddress(t *testing.T) {
	tests := []struct{ name, addr, port, want string }{
		{"container default", "", "", ":8080"},
		{"buildpack port", "", "9090", ":9090"},
		{"explicit address", "127.0.0.1:8181", "9090", "127.0.0.1:8181"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ADDR", tt.addr)
			t.Setenv("PORT", tt.port)
			if got := listenAddress(); got != tt.want {
				t.Fatalf("listenAddress() = %q, want %q", got, tt.want)
			}
		})
	}
}

// Fixtures exist only in tests; the running app exclusively uses MySQL.
type testStore struct{ broken bool }

func (s testStore) List(ctx context.Context, query string) ([]workshop, error) {
	if s.broken {
		return nil, errors.New("database offline")
	}
	items := []workshop{
		{Slug: "making-space", Title: "Making space for good ideas", Category: "Design"},
		{Slug: "web-fundamentals", Title: "A friendlier introduction to the web", Category: "Technology"},
		{Slug: "better-stories", Title: "Small stories, bigger impact", Category: "Writing"},
	}
	matches := []workshop{}
	for _, item := range items {
		if strings.Contains(strings.ToLower(item.Title+" "+item.Category), strings.ToLower(query)) {
			matches = append(matches, item)
		}
	}
	return matches, nil
}
func (s testStore) Find(ctx context.Context, slug string) (workshop, error) {
	if s.broken {
		return workshop{}, errors.New("database offline")
	}
	items, _ := s.List(ctx, "")
	for _, item := range items {
		if item.Slug == slug {
			return item, nil
		}
	}
	return workshop{}, sql.ErrNoRows
}

func TestDatabaseFailureDoesNotLookLikeAnEmptyCatalogue(t *testing.T) {
	for _, path := range []string{"/", "/workshops/making-space"} {
		response := httptest.NewRecorder()
		newRouter(testStore{broken: true}).ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		if response.Code != 503 {
			t.Fatalf("%s: got %d", path, response.Code)
		}
	}
}
