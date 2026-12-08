package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	logging(newMux()).ServeHTTP(rec, req)
	return rec
}

func TestPing(t *testing.T) {
	rec := do(http.MethodGet, "/ping", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"message":"pong"}` {
		t.Errorf("body = %s, want {\"message\":\"pong\"}", got)
	}
}

func TestEcho(t *testing.T) {
	rec := do(http.MethodPost, "/echo", `{"name":"gopher"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"name":"gopher"}` {
		t.Errorf("body = %s, want {\"name\":\"gopher\"}", got)
	}
}

func TestEchoBadRequests(t *testing.T) {
	oversized := `{"data":"` + strings.Repeat("a", maxBodyBytes) + `"}`

	tests := []struct {
		name string
		body string
	}{
		{"invalid JSON", `{not json}`},
		{"empty body", ``},
		{"oversized body", oversized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(http.MethodPost, "/echo", tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestMethodNotAllowed(t *testing.T) {
	tests := []struct{ method, path string }{
		{http.MethodPost, "/ping"},
		{http.MethodGet, "/echo"},
		{http.MethodPut, "/echo"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := do(tt.method, tt.path, "")
			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
			}
		})
	}
}
