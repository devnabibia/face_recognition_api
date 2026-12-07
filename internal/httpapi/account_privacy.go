package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

// exportAccount returns the authenticated user's application data without
// exposing password hashes, bearer tokens, or other users' records.
func (s *Server) exportAccount(w http.ResponseWriter, r *http.Request) {
	id := userID(r)
	var profile struct {
		ID      int64  `json:"id"`
		Name    string `json:"name"`
		Email   string `json:"email"`
		Entries int    `json:"analyses"`
		Joined  string `json:"joined"`
	}
	if err := s.db.QueryRow(r.Context(), `SELECT id,name,email,entries,joined::text FROM users WHERE id=$1`, id).
		Scan(&profile.ID, &profile.Name, &profile.Email, &profile.Entries, &profile.Joined); err != nil {
		fail(w, 500, "could not export account")
		return
	}

	recognitions, err := s.db.Query(r.Context(), `SELECT id,provider,status,created_at::text,face_count,image_width,image_height FROM recognition_events WHERE user_id=$1 ORDER BY created_at DESC`, id)
	if err != nil {
		fail(w, 500, "could not export account")
		return
	}
	defer recognitions.Close()
	events := make([]map[string]any, 0)
	for recognitions.Next() {
		var eventID int64
		var provider, status, created string
		var faceCount, imageWidth, imageHeight int
		if err := recognitions.Scan(&eventID, &provider, &status, &created, &faceCount, &imageWidth, &imageHeight); err != nil {
			fail(w, 500, "could not export account")
			return
		}
		events = append(events, map[string]any{
			"id": eventID, "provider": provider, "status": status, "created_at": created,
			"face_count": faceCount, "image_width": imageWidth, "image_height": imageHeight,
		})
	}
	if err := recognitions.Err(); err != nil {
		fail(w, 500, "could not export account")
		return
	}

	visionRows, err := s.db.Query(r.Context(), `SELECT capability,result_count,image_width,image_height,processing_ms,created_at::text FROM vision_events WHERE user_id=$1 ORDER BY created_at DESC`, id)
	if err != nil {
		fail(w, 500, "could not export account")
		return
	}
	defer visionRows.Close()
	visionHistory := make([]map[string]any, 0)
	for visionRows.Next() {
		var capability, created string
		var resultCount, width, height int
		var processingMS int64
		if err := visionRows.Scan(&capability, &resultCount, &width, &height, &processingMS, &created); err != nil {
			fail(w, 500, "could not export account")
			return
		}
		visionHistory = append(visionHistory, map[string]any{"capability": capability, "result_count": resultCount, "image_width": width, "image_height": height, "processing_ms": processingMS, "created_at": created})
	}
	if err := visionRows.Err(); err != nil {
		fail(w, 500, "could not export account")
		return
	}

	security, err := s.db.Query(r.Context(), `SELECT event_type,created_at::text FROM security_events WHERE user_id=$1 ORDER BY created_at DESC`, id)
	if err != nil {
		fail(w, 500, "could not export account")
		return
	}
	defer security.Close()
	securityEvents := make([]map[string]string, 0)
	for security.Next() {
		var kind, created string
		if err := security.Scan(&kind, &created); err != nil {
			fail(w, 500, "could not export account")
			return
		}
		securityEvents = append(securityEvents, map[string]string{"event_type": kind, "created_at": created})
	}
	if err := security.Err(); err != nil {
		fail(w, 500, "could not export account")
		return
	}

	consent := map[string]any{"granted": false}
	var granted bool
	var purpose, version, grantedAt string
	if err := s.db.QueryRow(r.Context(), `SELECT revoked_at IS NULL,purpose,consent_version,granted_at::text FROM biometric_consents WHERE user_id=$1`, id).Scan(&granted, &purpose, &version, &grantedAt); err == nil {
		consent = map[string]any{"granted": granted, "purpose": purpose, "consent_version": version, "granted_at": grantedAt}
	} else if err != pgx.ErrNoRows {
		fail(w, 500, "could not export account")
		return
	}

	consentRows, err := s.db.Query(r.Context(), `SELECT action,purpose,consent_version,created_at::text FROM biometric_consent_events WHERE user_id=$1 ORDER BY created_at DESC`, id)
	if err != nil {
		fail(w, 500, "could not export account")
		return
	}
	defer consentRows.Close()
	consentHistory := make([]map[string]string, 0)
	for consentRows.Next() {
		var action, consentPurpose, consentVersion, created string
		if err := consentRows.Scan(&action, &consentPurpose, &consentVersion, &created); err != nil {
			fail(w, 500, "could not export account")
			return
		}
		consentHistory = append(consentHistory, map[string]string{
			"action": action, "purpose": consentPurpose, "consent_version": consentVersion, "created_at": created,
		})
	}
	if err := consentRows.Err(); err != nil {
		fail(w, 500, "could not export account")
		return
	}

	sessions, err := s.db.Query(r.Context(), `SELECT user_agent,ip_address,created_at::text,last_seen_at::text,expires_at::text,COALESCE(revoked_at::text,'') FROM user_sessions WHERE user_id=$1 ORDER BY created_at DESC`, id)
	if err != nil {
		fail(w, 500, "could not export account")
		return
	}
	defer sessions.Close()
	sessionHistory := make([]map[string]any, 0)
	for sessions.Next() {
		var agent, ip, created, lastSeen, expires string
		var revoked string
		if err := sessions.Scan(&agent, &ip, &created, &lastSeen, &expires, &revoked); err != nil {
			fail(w, 500, "could not export account")
			return
		}
		sessionHistory = append(sessionHistory, map[string]any{
			"user_agent": agent, "ip_address": ip, "created_at": created,
			"last_seen_at": lastSeen, "expires_at": expires, "revoked_at": revoked,
		})
	}
	if err := sessions.Err(); err != nil {
		fail(w, 500, "could not export account")
		return
	}

	w.Header().Set("Content-Disposition", `attachment; filename="smartbrain-account-export.json"`)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"profile": profile,
		"recognition_history": events,
		"vision_history": visionHistory,
		"security_events": securityEvents,
		"sessions": sessionHistory,
		"biometric_consent": consent,
		"biometric_consent_history": consentHistory,
		"exported_at": time.Now().UTC().Format(time.RFC3339),
	})
}

// deleteAccount requires the current password and an explicit confirmation.
// Foreign-key cascades remove the account's related history and consent data.
func (s *Server) deleteAccount(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password     string `json:"password"`
		Confirmation string `json:"confirmation"`
	}
	if err := decode(w, r, &in); err != nil {
		fail(w, 400, "invalid request body")
		return
	}
	if in.Confirmation != "DELETE MY ACCOUNT" || in.Password == "" {
		fail(w, 400, `provide your password and confirmation "DELETE MY ACCOUNT"`)
		return
	}
	var hash string
	if err := s.db.QueryRow(r.Context(), `SELECT password_hash FROM login l JOIN users u ON u.email=l.email WHERE u.id=$1`, userID(r)).Scan(&hash); err != nil {
		fail(w, 401, "could not verify account credentials")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		fail(w, 401, "password is incorrect")
		return
	}
	if _, err := s.db.Exec(r.Context(), `DELETE FROM users WHERE id=$1`, userID(r)); err != nil {
		fail(w, 500, "could not delete account data")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
