package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/devnabibia/face_recognition_api/internal/config"
	"github.com/devnabibia/face_recognition_api/internal/database"
)

func TestAccountSessionsAndPrivacyIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	db, err := database.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	defer db.Close()

	handler := New(config.Config{JWTSecret: "integration-test-secret-at-least-32-chars", AllowedOrigins: "http://localhost:5173", RecognitionURL: "http://127.0.0.1:1"}, db)
	newAccount := func(label string) (string, string) {
		t.Helper()
		email := fmt.Sprintf("smartbrain-%s-%d@example.test", label, time.Now().UnixNano())
		body, _ := json.Marshal(map[string]string{"name": "Integration User", "email": email, "password": "StrongTestPassword123"})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("register returned %d: %s", rec.Code, rec.Body.String())
		}
		var response struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Token == "" {
			t.Fatalf("registration did not return token: %v", err)
		}
		return email, response.Token
	}
	call := func(method, path, token string, body []byte) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	email, token := newAccount("sessions")
	defer db.Exec(context.Background(), "DELETE FROM users WHERE email=$1", email)
	consent := call(http.MethodGet, "/api/v1/biometric-consent", token, nil)
	if consent.Code != http.StatusOK {
		t.Fatalf("read consent returned %d: %s", consent.Code, consent.Body.String())
	}
	grant := call(http.MethodPut, "/api/v1/biometric-consent", token, []byte(`{"consent":true,"consent_version":"2026-12-06-v1"}`))
	if grant.Code != http.StatusOK {
		t.Fatalf("grant consent returned %d: %s", grant.Code, grant.Body.String())
	}
	revokeConsent := call(http.MethodDelete, "/api/v1/biometric-consent", token, nil)
	if revokeConsent.Code != http.StatusOK {
		t.Fatalf("revoke consent returned %d: %s", revokeConsent.Code, revokeConsent.Body.String())
	}
	list := call(http.MethodGet, "/api/v1/sessions", token, nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list sessions returned %d: %s", list.Code, list.Body.String())
	}
	var sessions struct {
		Sessions []sessionView `json:"sessions"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &sessions); err != nil || len(sessions.Sessions) != 1 || !sessions.Sessions[0].Current {
		t.Fatalf("unexpected session listing: %s (%v)", list.Body.String(), err)
	}
	revoke := call(http.MethodDelete, fmt.Sprintf("/api/v1/sessions/%d", sessions.Sessions[0].ID), token, nil)
	if revoke.Code != http.StatusOK {
		t.Fatalf("revoke session returned %d: %s", revoke.Code, revoke.Body.String())
	}
	profile := call(http.MethodGet, "/api/v1/profile", token, nil)
	if profile.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token still accessed profile: %d", profile.Code)
	}

	deleteEmail, deleteToken := newAccount("deletion")
	var deleteUserID int64
	if err := db.QueryRow(context.Background(), "SELECT id FROM users WHERE email=$1", deleteEmail).Scan(&deleteUserID); err != nil {
		t.Fatalf("load export test user: %v", err)
	}
	if _, err := db.Exec(context.Background(), `INSERT INTO recognition_events(user_id,provider,status,face_count,image_width,image_height) VALUES($1,'opencv-haar-cascade','completed',2,640,480)`, deleteUserID); err != nil {
		t.Fatalf("seed detection summary: %v", err)
	}
	grantExportConsent := call(http.MethodPut, "/api/v1/biometric-consent", deleteToken, []byte(`{"consent":true,"consent_version":"2026-12-06-v1"}`))
	if grantExportConsent.Code != http.StatusOK {
		t.Fatalf("grant export consent returned %d: %s", grantExportConsent.Code, grantExportConsent.Body.String())
	}
	revokeExportConsent := call(http.MethodDelete, "/api/v1/biometric-consent", deleteToken, nil)
	if revokeExportConsent.Code != http.StatusOK {
		t.Fatalf("revoke export consent returned %d: %s", revokeExportConsent.Code, revokeExportConsent.Body.String())
	}

	export := call(http.MethodGet, "/api/v1/account/export", deleteToken, nil)
	if export.Code != http.StatusOK {
		t.Fatalf("account export returned %d: %s", export.Code, export.Body.String())
	}
	var exported struct {
		RecognitionHistory []struct {
			FaceCount   int `json:"face_count"`
			ImageWidth  int `json:"image_width"`
			ImageHeight int `json:"image_height"`
		} `json:"recognition_history"`
		ConsentHistory []struct {
			Action string `json:"action"`
		} `json:"biometric_consent_history"`
	}
	if err := json.Unmarshal(export.Body.Bytes(), &exported); err != nil {
		t.Fatalf("decode account export: %v", err)
	}
	if len(exported.RecognitionHistory) != 1 || exported.RecognitionHistory[0].FaceCount != 2 || exported.RecognitionHistory[0].ImageWidth != 640 || exported.RecognitionHistory[0].ImageHeight != 480 {
		t.Fatalf("export is missing detection summary fields: %s", export.Body.String())
	}
	if len(exported.ConsentHistory) != 2 || exported.ConsentHistory[0].Action == exported.ConsentHistory[1].Action {
		t.Fatalf("export is missing consent grant/revoke history: %s", export.Body.String())
	}

	deleteBody, _ := json.Marshal(map[string]string{"password": "StrongTestPassword123", "confirmation": "DELETE MY ACCOUNT"})
	deleted := call(http.MethodDelete, "/api/v1/account", deleteToken, deleteBody)
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("account deletion returned %d: %s", deleted.Code, deleted.Body.String())
	}
	var exists bool
	if err := db.QueryRow(context.Background(), "SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)", deleteEmail).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("account still exists after deletion")
	}
}
