package httpapi

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type securityEvent struct {
	ID int64 `json:"id"`
	EventType string `json:"event_type"`
	CreatedAt time.Time `json:"created_at"`
}

type adminUser struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
	Entries int `json:"entries"`
	Role string `json:"role"`
	Status string `json:"status"`
	Joined time.Time `json:"joined"`
}

func (s *Server) isAdminEmail(email string) bool {
	for _, candidate := range strings.Split(s.cfg.AdminEmails, ",") {
		if strings.EqualFold(strings.TrimSpace(candidate), strings.TrimSpace(email)) && strings.TrimSpace(candidate) != "" {
			return true
		}
	}
	return false
}

func (s *Server) isAdmin(r *http.Request) bool {
	var email string
	if err := s.db.QueryRow(r.Context(), "SELECT email FROM users WHERE id=$1", userID(r)).Scan(&email); err != nil {
		return false
	}
	return s.isAdminEmail(email)
}

func (s *Server) recordSecurityEvent(r *http.Request, id int64, eventType string) {
	_, _ = s.db.Exec(r.Context(), "INSERT INTO security_events(user_id,event_type) VALUES($1,$2)", id, eventType)
}

func (s *Server) securityEvents(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(), "SELECT id,event_type,created_at FROM security_events WHERE user_id=$1 ORDER BY created_at DESC LIMIT 50", userID(r))
	if err != nil { fail(w,500,"could not load security events"); return }
	defer rows.Close()
	events := make([]securityEvent,0)
	for rows.Next() {
		var event securityEvent
		if err := rows.Scan(&event.ID,&event.EventType,&event.CreatedAt); err != nil { fail(w,500,"could not load security events"); return }
		events=append(events,event)
	}
	if err := rows.Err(); err != nil { fail(w,500,"could not load security events"); return }
	writeJSON(w,200,map[string]any{"events":events})
}

func (s *Server) adminUsers(w http.ResponseWriter, r *http.Request) {
	if !s.isAdmin(r) { fail(w,http.StatusForbidden,"administrator access required"); return }
	rows,err:=s.db.Query(r.Context(),"SELECT id,name,email,entries,joined,status FROM users ORDER BY joined DESC LIMIT 200")
	if err!=nil { fail(w,500,"could not load users"); return }
	defer rows.Close()
	users:=make([]adminUser,0)
	for rows.Next() {
		var item adminUser
		if err:=rows.Scan(&item.ID,&item.Name,&item.Email,&item.Entries,&item.Joined,&item.Status); err!=nil { fail(w,500,"could not load users"); return }
		item.Role="user"
		if s.isAdminEmail(item.Email) { item.Role="admin" }
		users=append(users,item)
	}
	if err:=rows.Err(); err!=nil { fail(w,500,"could not load users"); return }
	writeJSON(w,200,map[string]any{"users":users})
}

func (s *Server) adminSecurityEvents(w http.ResponseWriter, r *http.Request) {
	if !s.isAdmin(r) { fail(w,http.StatusForbidden,"administrator access required"); return }
	rows,err:=s.db.Query(r.Context(),"SELECT id,user_id,event_type,created_at FROM security_events ORDER BY created_at DESC LIMIT 200")
	if err!=nil { fail(w,500,"could not load security events"); return }
	defer rows.Close()
	type event struct { ID int64 `json:"id"`; UserID int64 `json:"user_id"`; EventType string `json:"event_type"`; CreatedAt time.Time `json:"created_at"` }
	events:=make([]event,0)
	for rows.Next() { var item event; if err:=rows.Scan(&item.ID,&item.UserID,&item.EventType,&item.CreatedAt); err!=nil { fail(w,500,"could not load security events"); return }; events=append(events,item) }
	if err:=rows.Err(); err!=nil { fail(w,500,"could not load security events"); return }
	writeJSON(w,200,map[string]any{"events":events})
}


// recordFailedLogin records failures only for known accounts, while the public
// response remains identical for unknown emails to avoid account enumeration.
func (s *Server) recordFailedLogin(r *http.Request, email string) {
	var id int64
	if err := s.db.QueryRow(r.Context(), "SELECT id FROM users WHERE email=$1", email).Scan(&id); err != nil { return }
	s.recordSecurityEvent(r, id, "auth.login.failed")
	var failures int
	if err := s.db.QueryRow(r.Context(), "SELECT COUNT(*) FROM security_events WHERE user_id=$1 AND event_type='auth.login.failed' AND created_at > NOW() - INTERVAL '15 minutes'", id).Scan(&failures); err == nil && failures == 5 {
		s.recordSecurityEvent(r, id, "security.alert.repeated_failed_logins")
	}
}

func (s *Server) adminMetrics(w http.ResponseWriter, r *http.Request) {
	if !s.isAdmin(r) { fail(w, http.StatusForbidden, "administrator access required"); return }
	var users, suspended, recognitions, recognitions24h, security24h int64
	var objectAnalyses, ocrAnalyses, objectsDetected, wordsExtracted, vision24h int64
	ctx := r.Context()
	if err := s.db.QueryRow(ctx, "SELECT COUNT(*), COUNT(*) FILTER (WHERE status='suspended') FROM users").Scan(&users, &suspended); err != nil { fail(w,500,"could not load metrics"); return }
	if err := s.db.QueryRow(ctx, "SELECT COUNT(*), COUNT(*) FILTER (WHERE created_at > NOW() - INTERVAL '24 hours') FROM recognition_events").Scan(&recognitions, &recognitions24h); err != nil { fail(w,500,"could not load metrics"); return }
	if err := s.db.QueryRow(ctx, "SELECT COUNT(*) FILTER (WHERE capability='object_detection'), COUNT(*) FILTER (WHERE capability='ocr'), COALESCE(SUM(result_count) FILTER (WHERE capability='object_detection'),0), COALESCE(SUM(result_count) FILTER (WHERE capability='ocr'),0), COUNT(*) FILTER (WHERE created_at > NOW() - INTERVAL '24 hours') FROM vision_events").Scan(&objectAnalyses, &ocrAnalyses, &objectsDetected, &wordsExtracted, &vision24h); err != nil { fail(w,500,"could not load metrics"); return }
	if err := s.db.QueryRow(ctx, "SELECT COUNT(*) FROM security_events WHERE created_at > NOW() - INTERVAL '24 hours'").Scan(&security24h); err != nil { fail(w,500,"could not load metrics"); return }
	writeJSON(w,200,map[string]int64{"users":users,"suspended_users":suspended,"recognitions":recognitions,"recognitions_last_24h":recognitions24h,"security_events_last_24h":security24h,"object_analyses":objectAnalyses,"ocr_analyses":ocrAnalyses,"objects_detected":objectsDetected,"words_extracted":wordsExtracted,"vision_analyses_last_24h":vision24h})
}

func (s *Server) updateUserStatus(w http.ResponseWriter, r *http.Request) {
	if !s.isAdmin(r) { fail(w,http.StatusForbidden,"administrator access required"); return }
	targetID, err := strconv.ParseInt(r.PathValue("id"),10,64)
	if err != nil || targetID <= 0 { fail(w,400,"valid account ID is required"); return }
	var in struct { Status string `json:"status"` }
	if err := decode(w,r,&in); err != nil || (in.Status!="active" && in.Status!="suspended") { fail(w,400,"status must be active or suspended"); return }
	var email string
	if err := s.db.QueryRow(r.Context(),"SELECT email FROM users WHERE id=$1",targetID).Scan(&email); err != nil { fail(w,404,"account not found"); return }
	if s.isAdminEmail(email) { fail(w,400,"administrator accounts cannot be suspended here"); return }
	if _,err := s.db.Exec(r.Context(),"UPDATE users SET status=$1 WHERE id=$2",in.Status,targetID); err != nil { fail(w,500,"could not update account status"); return }
	s.recordSecurityEvent(r,userID(r),"admin.user."+in.Status+":"+strconv.FormatInt(targetID,10))
	writeJSON(w,200,map[string]any{"id":targetID,"status":in.Status})
}

func (s *Server) exportAdminUsers(w http.ResponseWriter, r *http.Request) {
	if !s.isAdmin(r) { fail(w,http.StatusForbidden,"administrator access required"); return }
	rows,err:=s.db.Query(r.Context(),"SELECT id,name,email,entries,status,joined FROM users ORDER BY joined DESC")
	if err!=nil { fail(w,500,"could not export users"); return }
	defer rows.Close()
	w.Header().Set("Content-Type","text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition","attachment; filename=smartbrain-users.csv")
	writer:=csv.NewWriter(w)
	_ = writer.Write([]string{"id","name","email","analyses","status","joined"})
	for rows.Next() {
		var id int64; var name,email,status string; var entries int; var joined time.Time
		if err:=rows.Scan(&id,&name,&email,&entries,&status,&joined); err!=nil { return }
		_ = writer.Write([]string{strconv.FormatInt(id,10),name,email,strconv.Itoa(entries),status,joined.UTC().Format(time.RFC3339)})
	}
	writer.Flush()
}
