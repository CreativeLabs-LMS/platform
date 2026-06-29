package handlers

import (
	"encoding/csv"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maths-lms/backend/internal/apperrors"
	"github.com/maths-lms/backend/internal/auth"
	"github.com/maths-lms/backend/internal/models"
)

func (h *Handler) schoolID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.GetString("school_id"))
	return id, err == nil
}

func (h *Handler) ListClassrooms(c *gin.Context) {
	schoolID, ok := h.schoolID(c)
	if !ok {
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodeAdminUnauthorized, nil)
		return
	}

	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT c.id, c.name, c.year_group, c.teacher_id,
		       COALESCE(t.display_name, ''),
		       (SELECT COUNT(*)::int FROM users p
		        WHERE p.school_id = c.school_id AND p.role = 'pupil' AND p.class_name = c.name)
		FROM classrooms c
		LEFT JOIN users t ON t.id = c.teacher_id
		WHERE c.school_id = $1
		ORDER BY c.name
	`, schoolID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAdminQueryFailed, err)
		return
	}
	defer rows.Close()

	type classroom struct {
		ID          uuid.UUID  `json:"id"`
		Name        string     `json:"name"`
		YearGroup   *int       `json:"year_group,omitempty"`
		TeacherID   *uuid.UUID `json:"teacher_id,omitempty"`
		TeacherName string     `json:"teacher_name,omitempty"`
		PupilCount  int        `json:"pupil_count"`
	}
	var list []classroom
	for rows.Next() {
		var cl classroom
		var teacherID *uuid.UUID
		var teacherName string
		if rows.Scan(&cl.ID, &cl.Name, &cl.YearGroup, &teacherID, &teacherName, &cl.PupilCount) == nil {
			cl.TeacherID = teacherID
			cl.TeacherName = teacherName
			list = append(list, cl)
		}
	}
	if list == nil {
		list = []classroom{}
	}
	c.JSON(http.StatusOK, gin.H{"classrooms": list})
}

func (h *Handler) CreateClassroom(c *gin.Context) {
	schoolID, ok := h.schoolID(c)
	if !ok {
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodeAdminUnauthorized, nil)
		return
	}

	var req struct {
		Name      string `json:"name" binding:"required"`
		YearGroup *int   `json:"year_group"`
		TeacherID string `json:"teacher_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidPayload, nil)
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminClassroomNameReq, nil)
		return
	}

	var teacherID *uuid.UUID
	if req.TeacherID != "" {
		tid, err := uuid.Parse(req.TeacherID)
		if err != nil {
			apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidID, nil)
			return
		}
		var role string
		err = h.DB.QueryRow(c.Request.Context(), `
			SELECT role FROM users WHERE id = $1 AND school_id = $2
		`, tid, schoolID).Scan(&role)
		if err != nil || (role != string(models.RoleTeacher) && role != string(models.RoleSENCO)) {
			apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminTeacherNotFound, nil)
			return
		}
		teacherID = &tid
	}

	var id uuid.UUID
	err := h.DB.QueryRow(c.Request.Context(), `
		INSERT INTO classrooms (school_id, name, year_group, teacher_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, schoolID, name, req.YearGroup, teacherID).Scan(&id)
	if err != nil {
		apperrors.Write(c, http.StatusConflict, apperrors.CodeAdminClassroomExists, nil)
		return
	}

	if teacherID != nil {
		_, _ = h.DB.Exec(c.Request.Context(), `
			UPDATE users SET class_name = $1 WHERE id = $2 AND school_id = $3
		`, name, *teacherID, schoolID)
	}

	c.JSON(http.StatusCreated, gin.H{"id": id, "name": name})
}

func (h *Handler) UpdateClassroom(c *gin.Context) {
	schoolID, ok := h.schoolID(c)
	if !ok {
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodeAdminUnauthorized, nil)
		return
	}

	classID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidID, nil)
		return
	}

	var oldName string
	err = h.DB.QueryRow(c.Request.Context(), `
		SELECT name FROM classrooms WHERE id = $1 AND school_id = $2
	`, classID, schoolID).Scan(&oldName)
	if err != nil {
		apperrors.Write(c, http.StatusNotFound, apperrors.CodeAdminNotFound, nil)
		return
	}

	var req struct {
		Name      *string `json:"name"`
		YearGroup *int    `json:"year_group"`
		TeacherID *string `json:"teacher_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidPayload, nil)
		return
	}

	newName := oldName
	if req.Name != nil {
		newName = strings.TrimSpace(*req.Name)
		if newName == "" {
			apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminClassroomNameReq, nil)
			return
		}
	}

	var teacherID *uuid.UUID
	clearTeacher := false
	if req.TeacherID != nil {
		if *req.TeacherID == "" {
			clearTeacher = true
		} else {
			tid, err := uuid.Parse(*req.TeacherID)
			if err != nil {
				apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidID, nil)
				return
			}
			var role string
			err = h.DB.QueryRow(c.Request.Context(), `
				SELECT role FROM users WHERE id = $1 AND school_id = $2
			`, tid, schoolID).Scan(&role)
			if err != nil || (role != string(models.RoleTeacher) && role != string(models.RoleSENCO)) {
				apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminTeacherNotFound, nil)
				return
			}
			teacherID = &tid
		}
	}

	_, err = h.DB.Exec(c.Request.Context(), `
		UPDATE classrooms
		SET name = $1,
		    year_group = COALESCE($2::integer, year_group),
		    teacher_id = CASE WHEN $3::boolean THEN NULL::uuid WHEN $4::uuid IS NOT NULL THEN $4 ELSE teacher_id END
		WHERE id = $5 AND school_id = $6
	`, newName, req.YearGroup, clearTeacher, teacherID, classID, schoolID)
	if err != nil {
		apperrors.Write(c, http.StatusConflict, apperrors.CodeAdminConflict, err)
		return
	}

	if newName != oldName {
		_, _ = h.DB.Exec(c.Request.Context(), `
			UPDATE users SET class_name = $1
			WHERE school_id = $2 AND class_name = $3
		`, newName, schoolID, oldName)
	}

	if teacherID != nil {
		_, _ = h.DB.Exec(c.Request.Context(), `
			UPDATE users SET class_name = $1 WHERE id = $2 AND school_id = $3
		`, newName, *teacherID, schoolID)
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

func (h *Handler) DeleteClassroom(c *gin.Context) {
	schoolID, ok := h.schoolID(c)
	if !ok {
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodeAdminUnauthorized, nil)
		return
	}

	classID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidID, nil)
		return
	}

	var name string
	var pupilCount int
	err = h.DB.QueryRow(c.Request.Context(), `
		SELECT c.name,
		       (SELECT COUNT(*)::int FROM users p
		        WHERE p.school_id = c.school_id AND p.role = 'pupil' AND p.class_name = c.name)
		FROM classrooms c
		WHERE c.id = $1 AND c.school_id = $2
	`, classID, schoolID).Scan(&name, &pupilCount)
	if err != nil {
		apperrors.Write(c, http.StatusNotFound, apperrors.CodeAdminNotFound, nil)
		return
	}
	if pupilCount > 0 {
		apperrors.Write(c, http.StatusConflict, apperrors.CodeAdminClassroomHasPupils, nil)
		return
	}

	_, _ = h.DB.Exec(c.Request.Context(), `
		UPDATE users SET class_name = NULL
		WHERE school_id = $1 AND class_name = $2 AND role IN ('teacher', 'senco')
	`, schoolID, name)

	_, err = h.DB.Exec(c.Request.Context(), `
		DELETE FROM classrooms WHERE id = $1 AND school_id = $2
	`, classID, schoolID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAdminDeleteFailed, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListAdminUsers(c *gin.Context) {
	schoolID, ok := h.schoolID(c)
	if !ok {
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodeAdminUnauthorized, nil)
		return
	}

	roleFilter := c.Query("role")
	query := `
		SELECT id, username, display_name, role, year_group, class_name, created_at
		FROM users WHERE school_id = $1`
	args := []interface{}{schoolID}

	switch roleFilter {
	case "pupil":
		query += ` AND role = 'pupil'`
	case "teacher":
		query += ` AND role IN ('teacher', 'senco')`
	case "staff":
		query += ` AND role IN ('teacher', 'senco', 'headteacher', 'it_admin')`
	}
	query += ` ORDER BY display_name`

	rows, err := h.DB.Query(c.Request.Context(), query, args...)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAdminQueryFailed, err)
		return
	}
	defer rows.Close()

	type userRow struct {
		ID          uuid.UUID `json:"id"`
		Username    string    `json:"username"`
		DisplayName string    `json:"display_name"`
		Role        string    `json:"role"`
		YearGroup   *int      `json:"year_group,omitempty"`
		ClassName   *string   `json:"class_name,omitempty"`
		CreatedAt   time.Time `json:"created_at"`
	}
	var users []userRow
	for rows.Next() {
		var u userRow
		if rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.YearGroup, &u.ClassName, &u.CreatedAt) == nil {
			users = append(users, u)
		}
	}
	if users == nil {
		users = []userRow{}
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (h *Handler) CreateUser(c *gin.Context) {
	schoolID, ok := h.schoolID(c)
	if !ok {
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodeAdminUnauthorized, nil)
		return
	}

	var req struct {
		Username    string `json:"username" binding:"required"`
		DisplayName string `json:"display_name" binding:"required"`
		Role        string `json:"role" binding:"required"`
		YearGroup   *int   `json:"year_group"`
		ClassName   string `json:"class_name"`
		PIN         string `json:"pin"`
		Password    string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidPayload, nil)
		return
	}

	if !isAllowedRole(req.Role) {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidRole, nil)
		return
	}
	if req.Role == string(models.RolePupil) && req.PIN == "" {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminPinRequired, nil)
		return
	}
	if req.Role != string(models.RolePupil) && req.Password == "" {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminPasswordRequired, nil)
		return
	}

	var pinHash, passHash *string
	if req.Role == string(models.RolePupil) {
		h, err := auth.HashPIN(req.PIN)
		if err != nil {
			apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAdminHashFailed, err)
			return
		}
		pinHash = &h
	} else {
		h, err := auth.HashPassword(req.Password)
		if err != nil {
			apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAdminHashFailed, err)
			return
		}
		passHash = &h
	}

	var className *string
	if req.ClassName != "" {
		className = &req.ClassName
	}

	var id uuid.UUID
	err := h.DB.QueryRow(c.Request.Context(), `
		INSERT INTO users (school_id, role, username, display_name, year_group, class_name, pin_hash, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`, schoolID, req.Role, strings.TrimSpace(req.Username), strings.TrimSpace(req.DisplayName),
		req.YearGroup, className, pinHash, passHash).Scan(&id)
	if err != nil {
		apperrors.Write(c, http.StatusConflict, apperrors.CodeAdminUsernameExists, nil)
		return
	}

	if className != nil && (req.Role == string(models.RoleTeacher) || req.Role == string(models.RoleSENCO)) {
		_, _ = h.DB.Exec(c.Request.Context(), `
			UPDATE classrooms SET teacher_id = $1
			WHERE school_id = $2 AND name = $3
		`, id, schoolID, *className)
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *Handler) UpdateUser(c *gin.Context) {
	schoolID, ok := h.schoolID(c)
	if !ok {
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodeAdminUnauthorized, nil)
		return
	}

	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidID, nil)
		return
	}

	var req struct {
		DisplayName *string `json:"display_name"`
		YearGroup   *int    `json:"year_group"`
		ClassName   *string `json:"class_name"`
		PIN         *string `json:"pin"`
		Password    *string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidPayload, nil)
		return
	}

	var role string
	err = h.DB.QueryRow(c.Request.Context(), `
		SELECT role FROM users WHERE id = $1 AND school_id = $2
	`, userID, schoolID).Scan(&role)
	if err != nil {
		apperrors.Write(c, http.StatusNotFound, apperrors.CodeAdminNotFound, nil)
		return
	}

	var pinHash, passHash *string
	if req.PIN != nil && *req.PIN != "" {
		if role != string(models.RolePupil) {
			apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminPinStaffOnly, nil)
			return
		}
		h, err := auth.HashPIN(*req.PIN)
		if err != nil {
			apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAdminHashFailed, err)
			return
		}
		pinHash = &h
	}
	if req.Password != nil && *req.Password != "" {
		if role == string(models.RolePupil) {
			apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminPasswordPupilOnly, nil)
			return
		}
		h, err := auth.HashPassword(*req.Password)
		if err != nil {
			apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAdminHashFailed, err)
			return
		}
		passHash = &h
	}

	var classNameVal *string
	updateClass := false
	if req.ClassName != nil {
		updateClass = true
		classNameVal = req.ClassName
	}

	_, err = h.DB.Exec(c.Request.Context(), `
		UPDATE users SET
			display_name = COALESCE($1::text, display_name),
			year_group = COALESCE($2::integer, year_group),
			class_name = CASE WHEN $6::boolean THEN NULLIF($3::text, '') ELSE class_name END,
			pin_hash = COALESCE($4::text, pin_hash),
			password_hash = COALESCE($5::text, password_hash)
		WHERE id = $7 AND school_id = $8
	`, req.DisplayName, req.YearGroup, classNameVal, pinHash, passHash, updateClass, userID, schoolID)
	if err != nil {
		slog.Warn("admin update user failed", "user_id", userID, "error", err)
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAdminUpdateFailed, err)
		return
	}

	if updateClass && (role == string(models.RoleTeacher) || role == string(models.RoleSENCO)) {
		name := ""
		if classNameVal != nil {
			name = *classNameVal
		}
		if name != "" {
			_, _ = h.DB.Exec(c.Request.Context(), `
				UPDATE classrooms SET teacher_id = $1
				WHERE school_id = $2 AND name = $3
			`, userID, schoolID, name)
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

func isAllowedRole(role string) bool {
	switch role {
	case string(models.RolePupil), string(models.RoleTeacher), string(models.RoleSENCO),
		string(models.RoleHead), string(models.RoleITAdmin):
		return true
	}
	return false
}

func (h *Handler) BulkImportCSV(c *gin.Context) {
	schoolID, ok := h.schoolID(c)
	if !ok {
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodeAdminUnauthorized, nil)
		return
	}
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminCSVRequired, nil)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil || len(records) < 2 {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminCSVInvalid, nil)
		return
	}

	ctx := c.Request.Context()
	imported := 0
	for _, row := range records[1:] {
		if len(row) < 3 {
			continue
		}
		username, displayName, role := strings.TrimSpace(row[0]), strings.TrimSpace(row[1]), strings.TrimSpace(row[2])
		var yearGroup *int
		className := ""
		pin, password := "", ""
		if len(row) > 3 && row[3] != "" {
			y, _ := strconv.Atoi(strings.TrimSpace(row[3]))
			yearGroup = &y
		}
		if len(row) > 4 {
			className = strings.TrimSpace(row[4])
		}
		if len(row) > 5 {
			pin = strings.TrimSpace(row[5])
		}
		if len(row) > 6 {
			password = strings.TrimSpace(row[6])
		}
		var pinHash, passHash *string
		if role == "pupil" && pin != "" {
			hash, err := auth.HashPIN(pin)
			if err != nil {
				continue
			}
			pinHash = &hash
		} else if password != "" {
			hash, err := auth.HashPassword(password)
			if err != nil {
				continue
			}
			passHash = &hash
		}
		var cn *string
		if className != "" {
			cn = &className
		}
		_, err := h.DB.Exec(ctx, `
			INSERT INTO users (school_id, role, username, display_name, year_group, class_name, pin_hash, password_hash)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (school_id, username) DO NOTHING
		`, schoolID, role, username, displayName, yearGroup, cn, pinHash, passHash)
		if err == nil {
			imported++
		}
	}
	c.JSON(http.StatusOK, gin.H{"imported": imported})
}
