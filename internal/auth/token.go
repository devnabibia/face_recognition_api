package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

type Claims struct { UserID int64 `json:"sub"`; Expires int64 `json:"exp"` }

func Issue(userID int64, secret string, ttl time.Duration) (string, error) {
	if len(secret) < 32 { return "", errors.New("JWT_SECRET must contain at least 32 characters") }
	claims := Claims{UserID:userID, Expires:time.Now().Add(ttl).Unix()}
	payload, err := json.Marshal(claims); if err != nil { return "", err }
	body := base64.RawURLEncoding.EncodeToString(payload)
	signature := sign(body, secret)
	return body + "." + signature, nil
}
func Verify(token, secret string) (Claims, error) {
	var claims Claims
	parts := strings.Split(token, "."); if len(parts) != 2 { return claims, errors.New("invalid token") }
	expected := sign(parts[0], secret)
	if !hmac.Equal([]byte(expected), []byte(parts[1])) { return claims, errors.New("invalid token signature") }
	raw, err := base64.RawURLEncoding.DecodeString(parts[0]); if err != nil { return claims, err }
	if err := json.Unmarshal(raw, &claims); err != nil { return claims, err }
	if claims.UserID < 1 || claims.Expires <= time.Now().Unix() { return claims, errors.New("token expired") }
	return claims, nil
}
func sign(body, secret string) string { mac:=hmac.New(sha256.New, []byte(secret)); mac.Write([]byte(body)); return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)) }
var _ = strconv.IntSize
