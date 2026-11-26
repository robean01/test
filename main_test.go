package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	router := newRouter()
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
	newRouter().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader("title=changed")))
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
