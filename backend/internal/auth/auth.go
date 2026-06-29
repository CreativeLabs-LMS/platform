package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/maths-lms/backend/internal/models"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountLocked      = errors.New("account locked")
	ErrUserNotFound       = errors.New("user not found")
)

const bcryptCost = 12
const maxFailedAttempts = 5
const lockoutDuration = 15 * time.Minute

type Claims struct {
	UserID   string      `json:"user_id"`
	SchoolID string      `json:"school_id"`
	Role     models.Role `json:"role"`
	jwt.RegisteredClaims
}

type Service struct {
	db        *pgxpool.Pool
	jwtSecret []byte
	pupilExp  time.Duration
	staffExp  time.Duration
}

func NewService(db *pgxpool.Pool, jwtSecret string, pupilExp, staffExp time.Duration) *Service {
	return &Service{
		db:        db,
		jwtSecret: []byte(jwtSecret),
		pupilExp:  pupilExp,
		staffExp:  staffExp,
	}
}

func HashPIN(pin string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pin), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (s *Service) PupilLogin(ctx context.Context, schoolID uuid.UUID, username, pin string) (string, *models.User, error) {
	var user models.User
	var pinHash string
	var failedAttempts int
	var lockedUntil *time.Time

	err := s.db.QueryRow(ctx, `
		SELECT id, school_id, role, username, year_group, class_name, display_name, send_flags,
		       pin_hash, failed_login_attempts, locked_until
		FROM users WHERE school_id = $1 AND username = $2 AND role = 'pupil'
	`, schoolID, username).Scan(
		&user.ID, &user.SchoolID, &user.Role, &user.Username,
		&user.YearGroup, &user.ClassName, &user.DisplayName, &user.SENDFlags,
		&pinHash, &failedAttempts, &lockedUntil,
	)
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}

	if lockedUntil != nil && lockedUntil.After(time.Now()) {
		return "", nil, ErrAccountLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(pinHash), []byte(pin)); err != nil {
		failedAttempts++
		var lockUntil *time.Time
		if failedAttempts >= maxFailedAttempts {
			t := time.Now().Add(lockoutDuration)
			lockUntil = &t
		}
		_, _ = s.db.Exec(ctx, `
			UPDATE users SET failed_login_attempts = $1, locked_until = $2 WHERE id = $3
		`, failedAttempts, lockUntil, user.ID)
		return "", nil, ErrInvalidCredentials
	}

	_, _ = s.db.Exec(ctx, `
		UPDATE users SET failed_login_attempts = 0, locked_until = NULL, last_login = NOW() WHERE id = $1
	`, user.ID)

	token, err := s.generateToken(user, s.pupilExp)
	return token, &user, err
}

func (s *Service) StaffLogin(ctx context.Context, schoolID uuid.UUID, username, password string) (string, string, *models.User, error) {
	var user models.User
	var passwordHash string
	var failedAttempts int
	var lockedUntil *time.Time

	err := s.db.QueryRow(ctx, `
		SELECT id, school_id, role, username, year_group, class_name, display_name, send_flags,
		       password_hash, failed_login_attempts, locked_until
		FROM users WHERE school_id = $1 AND username = $2 AND role != 'pupil'
	`, schoolID, username).Scan(
		&user.ID, &user.SchoolID, &user.Role, &user.Username,
		&user.YearGroup, &user.ClassName, &user.DisplayName, &user.SENDFlags,
		&passwordHash, &failedAttempts, &lockedUntil,
	)
	if err != nil {
		return "", "", nil, ErrInvalidCredentials
	}

	if lockedUntil != nil && lockedUntil.After(time.Now()) {
		return "", "", nil, ErrAccountLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		failedAttempts++
		var lockUntil *time.Time
		if failedAttempts >= maxFailedAttempts {
			t := time.Now().Add(lockoutDuration)
			lockUntil = &t
		}
		_, _ = s.db.Exec(ctx, `
			UPDATE users SET failed_login_attempts = $1, locked_until = $2 WHERE id = $3
		`, failedAttempts, lockUntil, user.ID)
		return "", "", nil, ErrInvalidCredentials
	}

	_, _ = s.db.Exec(ctx, `
		UPDATE users SET failed_login_attempts = 0, locked_until = NULL, last_login = NOW() WHERE id = $1
	`, user.ID)

	accessToken, err := s.generateToken(user, s.staffExp)
	if err != nil {
		return "", "", nil, err
	}

	refreshToken, err := s.createRefreshToken(ctx, user.ID)
	return accessToken, refreshToken, &user, err
}

func (s *Service) RefreshToken(ctx context.Context, refreshToken string) (string, error) {
	hash := hashToken(refreshToken)
	var userID uuid.UUID
	var expiresAt time.Time

	err := s.db.QueryRow(ctx, `
		SELECT user_id, expires_at FROM refresh_tokens WHERE token_hash = $1
	`, hash).Scan(&userID, &expiresAt)
	if err != nil || expiresAt.Before(time.Now()) {
		return "", ErrInvalidCredentials
	}

	var user models.User
	err = s.db.QueryRow(ctx, `
		SELECT id, school_id, role, username, year_group, class_name, display_name, send_flags
		FROM users WHERE id = $1
	`, userID).Scan(
		&user.ID, &user.SchoolID, &user.Role, &user.Username,
		&user.YearGroup, &user.ClassName, &user.DisplayName, &user.SENDFlags,
	)
	if err != nil {
		return "", ErrUserNotFound
	}

	return s.generateToken(user, s.staffExp)
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	hash := hashToken(refreshToken)
	_, err := s.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE token_hash = $1`, hash)
	return err
}

func (s *Service) MintAccessToken(user models.User, expiry time.Duration) (string, error) {
	return s.generateToken(user, expiry)
}

type PlatformClaims struct {
	AdminID  string `json:"admin_id"`
	Username string `json:"username"`
	Scope    string `json:"scope"`
	jwt.RegisteredClaims
}

func (s *Service) MintPlatformToken(adminID uuid.UUID, username string, expiry time.Duration) (string, error) {
	claims := PlatformClaims{
		AdminID:  adminID.String(),
		Username: username,
		Scope:    "platform",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   adminID.String(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *Service) ParsePlatformToken(tokenString string) (*PlatformClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &PlatformClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*PlatformClaims)
	if !ok || !token.Valid || claims.Scope != "platform" {
		return nil, errors.New("invalid platform token")
	}
	return claims, nil
}

func (s *Service) ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func (s *Service) generateToken(user models.User, expiry time.Duration) (string, error) {
	claims := Claims{
		UserID:   user.ID.String(),
		SchoolID: user.SchoolID.String(),
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.ID.String(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *Service) createRefreshToken(ctx context.Context, userID uuid.UUID) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	hash := hashToken(token)
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	_, err := s.db.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)
	`, userID, hash, expiresAt)
	return token, err
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
