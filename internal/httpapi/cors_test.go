package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/devnabibia/face_recognition_api/internal/config"
)

func TestCORSAllowsConfiguredFrontendOrigin(t *testing.T) {
	server := &Server{cfg: config.Config{AllowedOrigins: "https://smartbrain-git-main-devnabibias-projects.vercel.app, https://smartbrain.example"}}
	called := false
	handler := server.cors(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	req.Header.Set("Origin", "https://smartbrain-git-main-devnabibias-projects.vercel.app")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || !called {
		t.Fatalf("expected request to reach handler, got status %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != req.Header.Get("Origin") {
		t.Fatalf("expected allowed origin header %q, got %q", req.Header.Get("Origin"), got)
	}
	if got := rec.Header().Get("Vary"); got != "Origin" {
		t.Fatalf("expected Vary: Origin, got %q", got)
	}
}

func TestCORSPreflightAllowsAuthorizationAndJSON(t *testing.T) {
	server := &Server{cfg: config.Config{AllowedOrigins: "https://smartbrain-git-main-devnabibias-projects.vercel.app"}}
	handler := server.cors(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("preflight must not reach the application handler")
	}))

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	req.Header.Set("Origin", "https://smartbrain-git-main-devnabibias-projects.vercel.app")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "authorization, content-type")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 preflight response, got %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); got != "Authorization, Content-Type" {
		t.Fatalf("unexpected allowed headers: %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Fatal("expected allowed methods header")
	}
}

func TestCORSDoesNotReflectUnknownOrigin(t *testing.T) {
	server := &Server{cfg: config.Config{AllowedOrigins: "https://smartbrain.example"}}
	handler := server.cors(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	req.Header.Set("Origin", "https://untrusted.example")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("did not expect unknown origin to be allowed, got %q", got)
	}
}
