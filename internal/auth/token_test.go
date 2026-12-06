package auth

import (
	"testing"
	"time"
)

func TestIssueAndVerify(t *testing.T) {
	secret := "test-secret-with-at-least-thirty-two-characters"
	token, err := Issue(42, secret, time.Minute)
	if err != nil { t.Fatal(err) }
	claims, err := Verify(token, secret)
	if err != nil { t.Fatal(err) }
	if claims.UserID != 42 { t.Fatalf("got user %d, want 42", claims.UserID) }
}
func TestVerifyRejectsWrongSecret(t *testing.T) {
	token, err := Issue(7, "test-secret-with-at-least-thirty-two-characters", time.Minute)
	if err != nil { t.Fatal(err) }
	if _, err := Verify(token, "another-secret-with-at-least-thirty-two-characters"); err == nil { t.Fatal("expected invalid signature error") }
}
func TestIssueRequiresStrongSecret(t *testing.T) {
	if _, err := Issue(1, "short", time.Minute); err == nil { t.Fatal("expected weak secret to be rejected") }
}
