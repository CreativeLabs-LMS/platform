package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/maths-lms/backend/internal/models"
)

func TestHashPIN_RoundTrip(t *testing.T) {
	hash, err := HashPIN("123456")
	if err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("123456")); err != nil {
		t.Fatalf("PIN hash mismatch: %v", err)
	}
}

func TestHashPassword_RoundTrip(t *testing.T) {
	hash, err := HashPassword("teacher123")
	if err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("teacher123")); err != nil {
		t.Fatalf("password hash mismatch: %v", err)
	}
}

func TestParseToken_RoundTrip(t *testing.T) {
	svc := NewService(nil, "test-secret-minimum-32-characters-long", time.Hour, time.Hour)
	user := models.User{
		ID:       uuid.MustParse("b0000000-0000-0000-0000-000000000001"),
		SchoolID: uuid.MustParse("a0000000-0000-0000-0000-000000000001"),
		Role:     models.RoleTeacher,
	}
	token, err := svc.generateToken(user, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := svc.ParseToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != user.ID.String() {
		t.Fatalf("user_id mismatch: %s", claims.UserID)
	}
	if claims.Role != models.RoleTeacher {
		t.Fatalf("role mismatch: %s", claims.Role)
	}
}

func TestParseToken_InvalidSecret(t *testing.T) {
	svc := NewService(nil, "secret-a-minimum-32-characters-long", time.Hour, time.Hour)
	user := models.User{
		ID:       uuid.New(),
		SchoolID: uuid.New(),
		Role:     models.RolePupil,
	}
	token, _ := svc.generateToken(user, time.Hour)
	other := NewService(nil, "secret-b-minimum-32-characters-long", time.Hour, time.Hour)
	if _, err := other.ParseToken(token); err == nil {
		t.Fatal("expected invalid token with wrong secret")
	}
}

func TestHashToken_Deterministic(t *testing.T) {
	a := hashToken("refresh-token-value")
	b := hashToken("refresh-token-value")
	if a != b {
		t.Fatalf("hashToken not deterministic: %s vs %s", a, b)
	}
}
