package httpapi

import (
  "net/http"
  "time"
)

const biometricConsentVersion = "2026-12-06-v1"

type biometricConsentRequest struct {
  Consent bool "json:\"consent\""
  ConsentVersion string "json:\"consent_version\""
}

func (s *Server) getBiometricConsent(w http.ResponseWriter, r *http.Request) {
  var granted bool; var version string; var grantedAt *time.Time
  err := s.db.QueryRow(r.Context(), "SELECT (revoked_at IS NULL), consent_version, granted_at FROM biometric_consents WHERE user_id=$1", userID(r)).Scan(&granted, &version, &grantedAt)
  if err != nil { if err.Error() == "no rows in result set" { writeJSON(w, 200, map[string]any{"granted":false,"purpose":"identity_verification","consent_version":biometricConsentVersion}); return }; fail(w,500,"could not load biometric consent"); return }
  writeJSON(w,200,map[string]any{"granted":granted,"purpose":"identity_verification","consent_version":version,"granted_at":grantedAt})
}

func (s *Server) grantBiometricConsent(w http.ResponseWriter, r *http.Request) {
  var in biometricConsentRequest
  if err := decode(w,r,&in); err != nil || !in.Consent || in.ConsentVersion != biometricConsentVersion { fail(w,400,"explicit consent and the current consent version are required"); return }
  tx,err:=s.db.Begin(r.Context()); if err!=nil { fail(w,500,"could not record consent"); return }; defer tx.Rollback(r.Context())
  _,err=tx.Exec(r.Context(), "INSERT INTO biometric_consents(user_id,purpose,consent_version,granted_at,revoked_at,updated_at) VALUES($1,'identity_verification',$2,NOW(),NULL,NOW()) ON CONFLICT(user_id) DO UPDATE SET purpose=EXCLUDED.purpose,consent_version=EXCLUDED.consent_version,granted_at=NOW(),revoked_at=NULL,updated_at=NOW()", userID(r), biometricConsentVersion)
  if err!=nil { fail(w,500,"could not record consent"); return }
  _,err=tx.Exec(r.Context(), "INSERT INTO biometric_consent_events(user_id,action,purpose,consent_version) VALUES($1,'granted','identity_verification',$2)",userID(r),biometricConsentVersion)
  if err!=nil { fail(w,500,"could not record consent audit"); return }
  if err=tx.Commit(r.Context()); err!=nil { fail(w,500,"could not record consent"); return }
  writeJSON(w,200,map[string]any{"granted":true,"purpose":"identity_verification","consent_version":biometricConsentVersion})
}

func (s *Server) revokeBiometricConsent(w http.ResponseWriter, r *http.Request) {
  tx,err:=s.db.Begin(r.Context()); if err!=nil { fail(w,500,"could not revoke consent"); return }; defer tx.Rollback(r.Context())
  tag,err:=tx.Exec(r.Context(), "UPDATE biometric_consents SET revoked_at=NOW(),updated_at=NOW() WHERE user_id=$1 AND revoked_at IS NULL",userID(r))
  if err!=nil { fail(w,500,"could not revoke consent"); return }
  if tag.RowsAffected()>0 { _,err=tx.Exec(r.Context(), "INSERT INTO biometric_consent_events(user_id,action,purpose,consent_version) VALUES($1,'revoked','identity_verification',$2)",userID(r),biometricConsentVersion); if err!=nil { fail(w,500,"could not record consent audit"); return } }
  if err=tx.Commit(r.Context()); err!=nil { fail(w,500,"could not revoke consent"); return }
  writeJSON(w,200,map[string]any{"granted":false,"purpose":"identity_verification"})
}
