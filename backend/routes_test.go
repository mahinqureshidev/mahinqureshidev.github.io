package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"portfolio/models"
	"strings"
	"testing"
)

func fakeSender(context.Context, models.ContactRequest) error {
	return nil
}

func TestReadRoutes(t *testing.T) {
	router := NewRouter(fakeSender)
	paths := []string{"health", "profile", "social-links", "skills", "projects", "experience", "expertise", "contact-types", "projects/sports-apis"}
	for _, path := range paths {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/"+path, nil))
		if response.Code != http.StatusOK {
			t.Errorf("%s: HTTP %d: %s", path, response.Code, response.Body)
		}
		if !json.Valid(response.Body.Bytes()) {
			t.Errorf("%s: invalid JSON: %s", path, response.Body)
		}
	}
}

func TestProjectFiltering(t *testing.T) {
	router := NewRouter(fakeSender)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/projects?type=backend", nil))
	var result models.ProjectList
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &result) != nil {
		t.Fatalf("bad response: %s", response.Body)
	}
	if len(result.Items) != 1 || result.Items[0].ID != "sports-apis" {
		t.Fatalf("expected sports-apis project, got %+v", result.Items)
	}

	tests := []struct {
		path string
		status int
	}{
		{"/api/v1/projects?type=unknown", http.StatusBadRequest},
		{"/api/v1/projects/missing", http.StatusNotFound},
	}
	for _, test := range tests {
		response = httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != test.status {
			t.Errorf("%s: got %d want %d", test.path, response.Code, test.status)
		}
	}
}

func TestContact(t *testing.T) {
	const valid = `{"name":" Jane Doe ","email":"jane@example.com","type":"Backend development","message":"Hello"}`
	sender := &contactTestSender{t: t}
	router := NewRouter(sender.send)

	for _, invalid := range []string{
		`{"name":"Jane","email":"invalid","type":"Other","message":"Hello"}`,
		`{"name":"Jane","email":"jane@example.com","type":"unknown","message":"Hello"}`,
		`{"name":"Jane","email":"jane@example.com","type":"Other","message":"Hello","extra":true}`,
	} {
		if response := authRequest(router, http.MethodPost, "/api/v1/contact", "", invalid); response.Code != http.StatusBadRequest {
			t.Errorf("invalid request got HTTP %d", response.Code)
		}
	}
	if response := authRequest(router, http.MethodPost, "/api/v1/contact", "", valid); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "sent") {
		t.Fatalf("valid inquiry failed: %s", response.Body)
	}
	if sender.calls != 1 {
		t.Errorf("expected one email call, got %d", sender.calls)
	}
	if response := authRequest(router, http.MethodPost, "/api/v1/contact", "", valid); response.Code != http.StatusOK {
		t.Fatalf("second inquiry failed: %s", response.Body)
	}
	if response := authRequest(router, http.MethodPost, "/api/v1/contact", "", valid); response.Code != http.StatusTooManyRequests {
		t.Errorf("rate limit got HTTP %d", response.Code)
	}
}

func TestEmailFailure(t *testing.T) {
	router := NewRouter(failingSender)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/contact",
		strings.NewReader(`{"name":"Jane","email":"jane@example.com","type":"Other","message":"Hello"}`))
	router.ServeHTTP(response, request)
	if response.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", response.Code)
	}
	if strings.Contains(response.Body.String(), "provider unavailable") {
		t.Error("internal provider error leaked")
	}
}

func TestCORS(t *testing.T) {
	t.Setenv("CONTACT_ALLOWED_ORIGIN", "https://mahinqureshidev.github.io")
	router := NewRouter(fakeSender)

	for _, test := range []struct {
		origin string
		status int
	}{
		{"https://mahinqureshidev.github.io", http.StatusNoContent},
		{"https://unrelated.example", http.StatusForbidden},
		{"http://localhost:8080", http.StatusNoContent},
	} {
		request := httptest.NewRequest(http.MethodOptions, "http://localhost:8080/api/v1/contact", nil)
		request.Header.Set("Origin", test.origin)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Errorf("%s: got %d want %d", test.origin, response.Code, test.status)
		}
		if test.status == http.StatusNoContent && response.Header().Get("Access-Control-Allow-Origin") != test.origin {
			t.Errorf("missing CORS response for %s", test.origin)
		}
	}
}

func TestExportPages(t *testing.T) {
	dir := t.TempDir()
	if err := ExportPages(dir); err != nil {
		t.Fatal(err)
	}
	for _, filename := range []string{"profile.json", "projects/category/backend.json", "projects/category/all.json", "projects/sports-apis.json", "contact-types.json"} {
		data, err := os.ReadFile(filepath.Join(dir, filename))
		if err != nil || !json.Valid(data) {
			t.Errorf("invalid snapshot %s: %v", filename, err)
		}
	}
}

type contactTestSender struct {
	t     *testing.T
	calls int
}

func (s *contactTestSender) send(_ context.Context, req models.ContactRequest) error {
	s.calls++
	if req.Name != "Jane Doe" || req.Type != "Backend development" {
		s.t.Errorf("unexpected request: %+v", req)
	}
	return nil
}

func failingSender(context.Context, models.ContactRequest) error {
	return errors.New("provider unavailable")
}

func TestRoutingErrors(t *testing.T) {
	router := NewRouter(fakeSender)
	tests := []struct {
		method string
		path   string
		status int
	}{
		{http.MethodPost, "/api/v1/profile", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/contact", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/unknown", http.StatusNotFound},
		{http.MethodGet, "/api/v1/projects/", http.StatusNotFound},
		{http.MethodGet, "/api/v1/projects/sports-apis/extra", http.StatusNotFound},
	}
	for _, test := range tests {
		response := authRequest(router, test.method, test.path, "", "")
		if response.Code != test.status || !json.Valid(response.Body.Bytes()) {
			t.Errorf("%s %s: got %d %s, want %d and JSON", test.method, test.path, response.Code, response.Body, test.status)
		}
		if test.status == http.StatusMethodNotAllowed && response.Header().Get("Allow") == "" {
			t.Error("missing Allow header")
		}
	}
}

func TestFrontendServing(t *testing.T) {
	t.Setenv("FRONTEND_DIR", "../frontend")
	router := NewRouter(fakeSender)
	response := authRequest(router, http.MethodGet, "/", "", "")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Mahin") {
		t.Fatalf("frontend response HTTP %d", response.Code)
	}
}
