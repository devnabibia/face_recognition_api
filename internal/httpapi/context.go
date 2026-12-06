package httpapi

import ("context"; "net/http")

type contextKey string
const userIDKey contextKey = "user_id"
func contextWithUser(r *http.Request,id int64) context.Context { return context.WithValue(r.Context(),userIDKey,id) }
func userID(r *http.Request) int64 { id,_:=r.Context().Value(userIDKey).(int64); return id }
