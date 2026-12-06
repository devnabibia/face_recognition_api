package httpapi

import ("context"; "net/http")

type contextKey string
const (
 userIDKey contextKey = "user_id"
 sessionIDKey contextKey = "session_id"
 sessionHashKey contextKey = "session_hash"
)
func contextWithUser(r *http.Request,id int64) context.Context { return context.WithValue(r.Context(),userIDKey,id) }
func contextWithSession(r *http.Request,id,sessionID int64,hash string) context.Context {
 ctx:=context.WithValue(r.Context(),userIDKey,id)
 ctx=context.WithValue(ctx,sessionIDKey,sessionID)
 return context.WithValue(ctx,sessionHashKey,hash)
}
func userID(r *http.Request) int64 { id,_:=r.Context().Value(userIDKey).(int64); return id }
func currentSessionID(r *http.Request) int64 { id,_:=r.Context().Value(sessionIDKey).(int64); return id }
func currentSessionHash(r *http.Request) string { value,_:=r.Context().Value(sessionHashKey).(string); return value }
