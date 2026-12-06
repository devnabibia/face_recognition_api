package httpapi

import (
	"net/http"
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
	rows,err:=s.db.Query(r.Context(),"SELECT id,name,email,entries,joined FROM users ORDER BY joined DESC LIMIT 200")
	if err!=nil { fail(w,500,"could not load users"); return }
	defer rows.Close()
	users:=make([]adminUser,0)
	for rows.Next() {
		var item adminUser
		if err:=rows.Scan(&item.ID,&item.Name,&item.Email,&item.Entries,&item.Joined); err!=nil { fail(w,500,"could not load users"); return }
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
