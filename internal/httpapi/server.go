package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
	"github.com/devnabibia/face_recognition_api/internal/auth"
	"github.com/devnabibia/face_recognition_api/internal/config"
	"github.com/devnabibia/face_recognition_api/internal/recognition"
)

type Server struct { cfg config.Config; db *pgxpool.Pool; mux *http.ServeMux }
type user struct { ID int64 `json:"id"`; Name string `json:"name"`; Email string `json:"email"`; Entries int `json:"entries"`; Joined time.Time `json:"joined"`; Role string `json:"role"`; Status string `json:"status"` }
type credentials struct { Name string `json:"name"`; Email string `json:"email"`; Password string `json:"password"` }

func New(cfg config.Config, db *pgxpool.Pool) http.Handler {
	s:=&Server{cfg:cfg,db:db,mux:http.NewServeMux()}
	s.mux.HandleFunc("GET /health",s.health)
	s.mux.HandleFunc("GET /health/details",s.healthDetails)
	s.mux.HandleFunc("POST /api/v1/auth/register",s.register)
	s.mux.HandleFunc("POST /api/v1/auth/login",s.login)
	s.mux.Handle("GET /api/v1/profile",s.requireAuth(http.HandlerFunc(s.profile)))
	s.mux.Handle("GET /api/v1/account/export",s.requireAuth(http.HandlerFunc(s.exportAccount)))
	s.mux.Handle("GET /api/v1/sessions",s.requireAuth(http.HandlerFunc(s.listSessions)))
	s.mux.Handle("DELETE /api/v1/sessions/{id}",s.requireAuth(http.HandlerFunc(s.revokeSession)))
	s.mux.Handle("POST /api/v1/auth/logout",s.requireAuth(http.HandlerFunc(s.logout)))
	s.mux.Handle("DELETE /api/v1/account",s.requireAuth(http.HandlerFunc(s.deleteAccount)))
	s.mux.Handle("PATCH /api/v1/profile",s.requireAuth(http.HandlerFunc(s.updateProfile)))
	s.mux.Handle("GET /api/v1/security/events",s.requireAuth(http.HandlerFunc(s.securityEvents)))
	s.mux.Handle("GET /api/v1/admin/users",s.requireAuth(http.HandlerFunc(s.adminUsers)))
	s.mux.Handle("GET /api/v1/admin/security-events",s.requireAuth(http.HandlerFunc(s.adminSecurityEvents)))
	s.mux.Handle("GET /api/v1/admin/metrics",s.requireAuth(http.HandlerFunc(s.adminMetrics)))
	s.mux.Handle("GET /api/v1/admin/export/users.csv",s.requireAuth(http.HandlerFunc(s.exportAdminUsers)))
	s.mux.Handle("PATCH /api/v1/admin/users/{id}/status",s.requireAuth(http.HandlerFunc(s.updateUserStatus)))
	s.mux.Handle("GET /api/v1/biometric-consent",s.requireAuth(http.HandlerFunc(s.getBiometricConsent)))
	s.mux.Handle("PUT /api/v1/biometric-consent",s.requireAuth(http.HandlerFunc(s.grantBiometricConsent)))
	s.mux.Handle("DELETE /api/v1/biometric-consent",s.requireAuth(http.HandlerFunc(s.revokeBiometricConsent)))
	s.mux.Handle("GET /api/v1/recognitions",s.requireAuth(http.HandlerFunc(s.history)))
	s.mux.Handle("POST /api/v1/recognitions",s.requireAuth(http.HandlerFunc(s.recognize)))
	s.mux.Handle("POST /api/v1/vision/objects", s.requireAuth(http.HandlerFunc(s.detectObjects)))
	s.mux.Handle("POST /api/v1/vision/ocr", s.requireAuth(http.HandlerFunc(s.extractImageText)))
	s.mux.Handle("GET /api/v1/vision/events", s.requireAuth(http.HandlerFunc(s.visionHistory)))
	s.mux.Handle("GET /api/v1/vision/analytics", s.requireAuth(http.HandlerFunc(s.visionAnalytics)))
	return securityHeaders(authRateLimit(s.cors(s.mux)))
}
func (s *Server) health(w http.ResponseWriter,r *http.Request) {
	if err:=s.db.Ping(r.Context()); err!=nil { fail(w,503,"database unavailable"); return }
	detectorStatus := "offline"
	ctx,cancel := context.WithTimeout(r.Context(),2*time.Second)
	defer cancel()
	req,err := http.NewRequestWithContext(ctx,http.MethodGet,strings.TrimRight(s.cfg.RecognitionURL,"/")+"/health",nil)
	if err == nil {
		client:=http.Client{Timeout:2*time.Second}
		if resp,requestErr:=client.Do(req); requestErr==nil {
			resp.Body.Close()
			if resp.StatusCode>=200 && resp.StatusCode<300 { detectorStatus="online" }
		}
	}
	writeJSON(w,200,map[string]string{"status":"ok","service":"smartbrain-api","database":"online","detector":detectorStatus})
}
func (s *Server) healthDetails(w http.ResponseWriter,r *http.Request) {
 databaseStatus := "online"
 if err:=s.db.Ping(r.Context()); err!=nil { databaseStatus="offline" }
 detectorStatus := "offline"
 ctx,cancel := context.WithTimeout(r.Context(),2*time.Second)
 defer cancel()
 req,err := http.NewRequestWithContext(ctx,http.MethodGet,strings.TrimRight(s.cfg.RecognitionURL,"/")+"/health",nil)
 if err==nil {
  client:=http.Client{Timeout:2*time.Second}
  if resp,requestErr:=client.Do(req); requestErr==nil { resp.Body.Close(); if resp.StatusCode>=200 && resp.StatusCode<300 { detectorStatus="online" } }
 }
 writeJSON(w,200,map[string]string{"api":"online","database":databaseStatus,"detector":detectorStatus})
}
func decode(w http.ResponseWriter,r *http.Request,dst any) error { dec:=json.NewDecoder(http.MaxBytesReader(w,r.Body,2<<20)); dec.DisallowUnknownFields(); return dec.Decode(dst) }
func (s *Server) register(w http.ResponseWriter,r *http.Request) {
	var in credentials
	if err:=decode(w,r,&in); err!=nil { fail(w,400,"invalid request body"); return }
	in.Name=strings.TrimSpace(in.Name); in.Email=strings.ToLower(strings.TrimSpace(in.Email))
	if len(in.Name)<2 || len(in.Name)>80 || !strings.Contains(in.Email,"@") || len(in.Email)>254 || len(in.Password)<8 || len(in.Password)>72 { fail(w,400,"provide a valid name, email and password (8–72 characters)"); return }
	hash,err:=bcrypt.GenerateFromPassword([]byte(in.Password),bcrypt.DefaultCost); if err!=nil { fail(w,500,"could not secure password"); return }
	tx,err:=s.db.Begin(r.Context()); if err!=nil { fail(w,500,"could not create account"); return }; defer tx.Rollback(r.Context())
	var id int64
	err=tx.QueryRow(r.Context(),`INSERT INTO users(name,email,entries) VALUES($1,$2,0) RETURNING id`,in.Name,in.Email).Scan(&id)
	if err!=nil { fail(w,409,"an account with that email may already exist"); return }
	_,err=tx.Exec(r.Context(),`INSERT INTO login(email,password_hash) VALUES($1,$2)`,in.Email,string(hash)); if err!=nil { fail(w,500,"could not create account"); return }
	if err=tx.Commit(r.Context()); err!=nil { fail(w,500,"could not create account"); return }
	s.recordSecurityEvent(r,id,"account.registered")
	s.respondWithToken(w,r,id)
}
func (s *Server) login(w http.ResponseWriter,r *http.Request) {
	var in credentials; if err:=decode(w,r,&in); err!=nil { fail(w,400,"invalid request body"); return }
	email:=strings.ToLower(strings.TrimSpace(in.Email)); if email=="" || in.Password=="" { fail(w,400,"email and password are required"); return }
	var id int64; var hash string
	err:=s.db.QueryRow(r.Context(),`SELECT u.id,l.password_hash FROM users u JOIN login l ON l.email=u.email WHERE u.email=$1`,email).Scan(&id,&hash)
	if err!=nil || bcrypt.CompareHashAndPassword([]byte(hash),[]byte(in.Password))!=nil { s.recordFailedLogin(r,email); fail(w,401,"invalid email or password"); return }
	var accountStatus string
	if err:=s.db.QueryRow(r.Context(),`SELECT status FROM users WHERE id=$1`,id).Scan(&accountStatus); err!=nil || accountStatus!="active" { fail(w,403,"this account is suspended"); return }
	s.recordSecurityEvent(r,id,"auth.login.succeeded")
	s.respondWithToken(w,r,id)
}
func (s *Server) respondWithToken(w http.ResponseWriter,r *http.Request,id int64) {
	token,err:=auth.Issue(id,s.cfg.JWTSecret,24*time.Hour); if err!=nil { fail(w,500,"authentication is not configured"); return }
	hash:=sha256.Sum256([]byte(token))
	host,_,err:=net.SplitHostPort(r.RemoteAddr); if err!=nil { host=r.RemoteAddr }
	var sessionID int64
	err=s.db.QueryRow(r.Context(),`INSERT INTO user_sessions(user_id,token_hash,user_agent,ip_address,expires_at,last_seen_at) VALUES($1,$2,$3,$4,NOW()+INTERVAL '24 hours',NOW()) RETURNING id`,id,hex.EncodeToString(hash[:]),r.UserAgent(),host).Scan(&sessionID)
	if err!=nil { fail(w,500,"could not create secure session"); return }
	writeJSON(w,200,map[string]any{"token":token,"token_type":"Bearer","expires_in":86400,"session_id":sessionID})
}
func (s *Server) requireAuth(next http.Handler) http.Handler { return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
	header:=strings.TrimSpace(r.Header.Get("Authorization")); parts:=strings.SplitN(header," ",2)
	if len(parts)!=2 || !strings.EqualFold(parts[0],"Bearer") { fail(w,401,"authentication required"); return }
	claims,err:=auth.Verify(parts[1],s.cfg.JWTSecret); if err!=nil { fail(w,401,"invalid or expired token"); return }
	var status string
	hash:=sha256.Sum256([]byte(parts[1]))
	var sessionID int64
	err=s.db.QueryRow(r.Context(),`SELECT s.id,u.status FROM user_sessions s JOIN users u ON u.id=s.user_id WHERE s.user_id=$1 AND s.token_hash=$2 AND s.revoked_at IS NULL AND s.expires_at>NOW()`,claims.UserID,hex.EncodeToString(hash[:])).Scan(&sessionID,&status)
	if err!=nil || status!="active" { fail(w,401,"session expired or revoked; sign in again"); return }
	_,_=s.db.Exec(r.Context(),`UPDATE user_sessions SET last_seen_at=NOW() WHERE id=$1`,sessionID)
	next.ServeHTTP(w,r.WithContext(contextWithSession(r,claims.UserID,sessionID,hex.EncodeToString(hash[:]))))
}) }
func (s *Server) updateProfile(w http.ResponseWriter,r *http.Request) {
	var in struct { Name string `json:"name"` }
	if err:=decode(w,r,&in); err!=nil { fail(w,400,"invalid request body"); return }
	in.Name=strings.TrimSpace(in.Name)
	if len(in.Name)<2 || len(in.Name)>80 { fail(w,400,"name must be between 2 and 80 characters"); return }
	tag,err:=s.db.Exec(r.Context(),`UPDATE users SET name=$1 WHERE id=$2`,in.Name,userID(r))
	if err!=nil || tag.RowsAffected()!=1 { fail(w,500,"could not update profile"); return }
	s.profile(w,r)
}
func (s *Server) profile(w http.ResponseWriter,r *http.Request) {
	id:=userID(r); var u user
	err:=s.db.QueryRow(r.Context(),`SELECT id,name,email,entries,joined,status FROM users WHERE id=$1`,id).Scan(&u.ID,&u.Name,&u.Email,&u.Entries,&u.Joined,&u.Status)
	if err!=nil { fail(w,404,"user not found"); return }; if s.isAdminEmail(u.Email) { u.Role="admin" } else { u.Role="user" }; writeJSON(w,200,u)
}
type recognitionEvent struct {
 ID int64 `json:"id"`
 Provider string `json:"provider"`
 Status string `json:"status"`
 FaceCount int `json:"face_count"`
 ImageWidth int `json:"image_width"`
 ImageHeight int `json:"image_height"`
 CreatedAt time.Time `json:"created_at"`
}
func (s *Server) history(w http.ResponseWriter, r *http.Request) {
 rows, err := s.db.Query(r.Context(), `SELECT id, provider, status, face_count, image_width, image_height, created_at FROM recognition_events WHERE user_id=$1 ORDER BY created_at DESC LIMIT 100`, userID(r))
 if err != nil { fail(w, 500, "could not load recognition history"); return }
 defer rows.Close()
 events := make([]recognitionEvent, 0)
 for rows.Next() {
  var event recognitionEvent
  if err := rows.Scan(&event.ID, &event.Provider, &event.Status, &event.FaceCount, &event.ImageWidth, &event.ImageHeight, &event.CreatedAt); err != nil { fail(w, 500, "could not load recognition history"); return }
  events = append(events, event)
 }
 if err := rows.Err(); err != nil { fail(w, 500, "could not load recognition history"); return }
 writeJSON(w, 200, map[string]any{"events": events})
}
const maxRecognitionImageBytes = 10 << 20

func (s *Server) recognize(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRecognitionImageBytes+(1<<20))
	reader, err := r.MultipartReader()
	if err != nil {
		fail(w, 400, "upload an image using multipart form field 'file'")
		return
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" || part.FileName() == "" {
		fail(w, 400, "image file is required")
		return
	}
	defer part.Close()
	imageBytes, err := io.ReadAll(io.LimitReader(part, maxRecognitionImageBytes+1))
	if err != nil {
		fail(w, 400, "could not read uploaded image")
		return
	}
	if len(imageBytes) == 0 {
		fail(w, 400, "image file is empty")
		return
	}
	if len(imageBytes) > maxRecognitionImageBytes {
		fail(w, 413, "image exceeds the 10 MB limit")
		return
	}
	contentType := strings.Split(http.DetectContentType(imageBytes), ";")[0]
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		fail(w, 415, "unsupported image type; upload a JPG, PNG or WebP file")
		return
	}

	client, err := recognition.NewWithKey(s.cfg.RecognitionURL, s.cfg.WorkerAPIKey)
	if err != nil {
		fail(w, 503, "OpenCV detection worker is not configured")
		return
	}
	result, err := client.AnalyzeImage(r.Context(), imageBytes, contentType)
	if err != nil {
		fail(w, 502, "face-detection worker request failed")
		return
	}

	tx, err := s.db.Begin(r.Context())
	if err != nil {
		fail(w, 500, "could not save recognition result")
		return
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(),
		`INSERT INTO recognition_events(user_id, provider, status, face_count, image_width, image_height) VALUES($1, 'opencv', 'completed', $2, $3, $4)`,
		userID(r), len(result.Faces), result.ImageWidth, result.ImageHeight); err != nil {
		fail(w, 500, "could not save recognition result")
		return
	}
	if _, err = tx.Exec(r.Context(), `UPDATE users SET entries = entries + 1 WHERE id = $1`, userID(r)); err != nil {
		fail(w, 500, "could not update recognition count")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		fail(w, 500, "could not save recognition result")
		return
	}
	writeJSON(w, 200, map[string]any{
		"provider":       "opencv",
		"faces_detected": len(result.Faces),
		"faces":          result.Faces,
		"image_width":    result.ImageWidth,
		"image_height":   result.ImageHeight,
		"model":           result.Model,
		"quality":         result.Quality,
	})
}
func (s *Server) cors(next http.Handler) http.Handler { allowed:=map[string]bool{}; for _,v:=range strings.Split(s.cfg.AllowedOrigins,","){ allowed[strings.TrimSpace(v)]=true }; return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
	origin:=r.Header.Get("Origin"); if allowed[origin] { w.Header().Set("Access-Control-Allow-Origin",origin); w.Header().Set("Vary","Origin") }
	w.Header().Set("Access-Control-Allow-Headers","Authorization, Content-Type"); w.Header().Set("Access-Control-Allow-Methods","GET, POST, PUT, PATCH, DELETE, OPTIONS")
	if r.Method==http.MethodOptions { w.WriteHeader(http.StatusNoContent); return }; next.ServeHTTP(w,r)
}) }
