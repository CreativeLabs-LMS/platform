package handlers

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/maths-lms/backend/internal/apperrors"
	"github.com/maths-lms/backend/internal/auth"
)

type PlatformAdmin struct {
	ID          uuid.UUID `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
}

func (h *Handler) PlatformHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true, "service": "platform-api"})
}

func (h *Handler) PlatformLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodePlatformInvalidPayload, nil)
		return
	}

	ctx := c.Request.Context()
	var admin PlatformAdmin
	var hash string
	err := h.DB.QueryRow(ctx, `
		SELECT id, username, display_name, password_hash FROM platform_admins WHERE username = $1
	`, req.Username).Scan(&admin.ID, &admin.Username, &admin.DisplayName, &hash)
	if err != nil {
		slog.Warn("platform login: user lookup failed", "username", req.Username, "error", err)
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodePlatformInvalidCreds, nil)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		slog.Warn("platform login: password mismatch", "username", req.Username)
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodePlatformInvalidCreds, nil)
		return
	}

	token, err := h.Auth.MintPlatformToken(admin.ID, admin.Username, 8*time.Hour)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodePlatformTokenFailed, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "admin": admin})
}

func (h *Handler) PlatformListSchools(c *gin.Context) {
	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT s.id, s.name, s.slug, s.local_authority, s.urn, s.created_at,
		       (SELECT COUNT(*)::int FROM users u WHERE u.school_id = s.id AND u.role = 'pupil') AS pupil_count,
		       (SELECT COUNT(*)::int FROM users u WHERE u.school_id = s.id AND u.role IN ('teacher','it_admin','headteacher','senco')) AS staff_count
		FROM schools s ORDER BY s.name
	`)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodePlatformQueryFailed, err)
		return
	}
	defer rows.Close()

	type row struct {
		ID             uuid.UUID `json:"id"`
		Name           string    `json:"name"`
		Slug           *string   `json:"slug,omitempty"`
		LocalAuthority *string   `json:"local_authority,omitempty"`
		URN            *string   `json:"urn,omitempty"`
		CreatedAt      time.Time `json:"created_at"`
		PupilCount     int       `json:"pupil_count"`
		StaffCount     int       `json:"staff_count"`
	}
	var list []row
	for rows.Next() {
		var r row
		if rows.Scan(&r.ID, &r.Name, &r.Slug, &r.LocalAuthority, &r.URN, &r.CreatedAt, &r.PupilCount, &r.StaffCount) == nil {
			list = append(list, r)
		}
	}
	if list == nil {
		list = []row{}
	}
	c.JSON(http.StatusOK, gin.H{"schools": list})
}

func (h *Handler) PlatformCreateSchool(c *gin.Context) {
	var req struct {
		Name           string `json:"name" binding:"required"`
		Slug           string `json:"slug" binding:"required"`
		URN            string `json:"urn"`
		LocalAuthority string `json:"local_authority"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodePlatformInvalidPayload, nil)
		return
	}

	var id uuid.UUID
	err := h.DB.QueryRow(c.Request.Context(), `
		INSERT INTO schools (name, slug, urn, local_authority)
		VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''))
		RETURNING id
	`, req.Name, req.Slug, req.URN, req.LocalAuthority).Scan(&id)
	if err != nil {
		apperrors.Write(c, http.StatusConflict, apperrors.CodePlatformSchoolConflict, nil)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *Handler) PlatformListSchoolAdmins(c *gin.Context) {
	schoolID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodePlatformInvalidSchoolID, nil)
		return
	}
	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT id, username, display_name, role, created_at
		FROM users WHERE school_id = $1 AND role IN ('it_admin', 'headteacher')
		ORDER BY display_name
	`, schoolID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodePlatformQueryFailed, err)
		return
	}
	defer rows.Close()

	type adminRow struct {
		ID          uuid.UUID `json:"id"`
		Username    string    `json:"username"`
		DisplayName string    `json:"display_name"`
		Role        string    `json:"role"`
		CreatedAt   time.Time `json:"created_at"`
	}
	var list []adminRow
	for rows.Next() {
		var r adminRow
		if rows.Scan(&r.ID, &r.Username, &r.DisplayName, &r.Role, &r.CreatedAt) == nil {
			list = append(list, r)
		}
	}
	if list == nil {
		list = []adminRow{}
	}
	c.JSON(http.StatusOK, gin.H{"admins": list})
}

func (h *Handler) PlatformCreateSchoolAdmin(c *gin.Context) {
	schoolID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodePlatformInvalidSchoolID, nil)
		return
	}
	var req struct {
		Username    string `json:"username" binding:"required"`
		DisplayName string `json:"display_name" binding:"required"`
		Password    string `json:"password" binding:"required"`
		Role        string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodePlatformInvalidPayload, nil)
		return
	}
	role := req.Role
	if role == "" {
		role = "it_admin"
	}
	if role != "it_admin" && role != "headteacher" {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodePlatformInvalidRole, nil)
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAdminHashFailed, err)
		return
	}
	var id uuid.UUID
	err = h.DB.QueryRow(c.Request.Context(), `
		INSERT INTO users (school_id, role, username, display_name, password_hash)
		VALUES ($1, $2, $3, $4, $5) RETURNING id
	`, schoolID, role, req.Username, req.DisplayName, hash).Scan(&id)
	if err != nil {
		apperrors.Write(c, http.StatusConflict, apperrors.CodePlatformUsernameExists, nil)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}
