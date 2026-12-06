package httpapi

import (
	"net/http"
	"strconv"
	"time"
)

type sessionView struct {
	ID int64 `json:"id"`
	UserAgent string `json:"user_agent"`
	IPAddress string `json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Current bool `json:"current"`
}

func (s *Server) listSessions(w http.ResponseWriter,r *http.Request) {
	rows,err:=s.db.Query(r.Context(),`SELECT id,user_agent,ip_address,created_at,last_seen_at,expires_at FROM user_sessions WHERE user_id=$1 AND revoked_at IS NULL AND expires_at>NOW() ORDER BY last_seen_at DESC`,userID(r))
	if err!=nil { fail(w,500,"could not load sessions"); return }
	defer rows.Close()
	items:=make([]sessionView,0)
	for rows.Next() {
		var item sessionView
		if err:=rows.Scan(&item.ID,&item.UserAgent,&item.IPAddress,&item.CreatedAt,&item.LastSeenAt,&item.ExpiresAt); err!=nil { fail(w,500,"could not load sessions"); return }
		item.Current=item.ID==currentSessionID(r)
		items=append(items,item)
	}
	if err:=rows.Err(); err!=nil { fail(w,500,"could not load sessions"); return }
	writeJSON(w,200,map[string]any{"sessions":items})
}

func (s *Server) revokeSession(w http.ResponseWriter,r *http.Request) {
	id,err:=strconv.ParseInt(r.PathValue("id"),10,64)
	if err!=nil||id<1 { fail(w,400,"valid session ID is required"); return }
	tag,err:=s.db.Exec(r.Context(),`UPDATE user_sessions SET revoked_at=NOW() WHERE id=$1 AND user_id=$2 AND revoked_at IS NULL`,id,userID(r))
	if err!=nil { fail(w,500,"could not revoke session"); return }
	if tag.RowsAffected()==0 { fail(w,404,"active session not found"); return }
	s.recordSecurityEvent(r,userID(r),"auth.session.revoked")
	writeJSON(w,200,map[string]any{"revoked":true,"session_id":id})
}

func (s *Server) logout(w http.ResponseWriter,r *http.Request) {
	tag,err:=s.db.Exec(r.Context(),`UPDATE user_sessions SET revoked_at=NOW() WHERE id=$1 AND user_id=$2 AND token_hash=$3 AND revoked_at IS NULL`,currentSessionID(r),userID(r),currentSessionHash(r))
	if err!=nil { fail(w,500,"could not sign out"); return }
	if tag.RowsAffected()==0 { fail(w,401,"session is already revoked"); return }
	s.recordSecurityEvent(r,userID(r),"auth.logout")
	w.WriteHeader(http.StatusNoContent)
}
