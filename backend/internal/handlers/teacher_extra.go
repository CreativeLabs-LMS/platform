package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maths-lms/backend/internal/apperrors"
	"github.com/maths-lms/backend/internal/models"
)

func (h *Handler) ListClassPupils(c *gin.Context) {
	schoolID, _ := uuid.Parse(c.GetString("school_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	role := c.GetString("role")
	className := c.Query("class_name")

	if className == "" && role == string(models.RoleTeacher) {
		var cn *string
		_ = h.DB.QueryRow(c.Request.Context(), `SELECT class_name FROM users WHERE id = $1`, userID).Scan(&cn)
		if cn != nil {
			className = *cn
		}
	}

	query := `SELECT id, username, display_name, year_group, class_name, send_flags FROM users WHERE school_id = $1 AND role = 'pupil'`
	args := []interface{}{schoolID}
	if className != "" {
		query += ` AND class_name = $2`
		args = append(args, className)
	}
	query += ` ORDER BY display_name`

	rows, err := h.DB.Query(c.Request.Context(), query, args...)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeTeacherQueryFailed, err)
		return
	}
	defer rows.Close()

	type pupilRow struct {
		ID          uuid.UUID       `json:"id"`
		Username    string          `json:"username"`
		DisplayName string          `json:"display_name"`
		YearGroup   *int            `json:"year_group,omitempty"`
		ClassName   *string         `json:"class_name,omitempty"`
		SendFlags   json.RawMessage `json:"send_flags,omitempty"`
	}
	var pupils []pupilRow
	for rows.Next() {
		var p pupilRow
		if rows.Scan(&p.ID, &p.Username, &p.DisplayName, &p.YearGroup, &p.ClassName, &p.SendFlags) == nil {
			pupils = append(pupils, p)
		}
	}
	if pupils == nil {
		pupils = []pupilRow{}
	}
	c.JSON(http.StatusOK, gin.H{"pupils": pupils})
}

func (h *Handler) ListPendingMarkings(c *gin.Context) {
	schoolID, _ := uuid.Parse(c.GetString("school_id"))
	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT ae.id, ae.pupil_id, u.display_name, ae.question_id,
		       iq.question_data->>'prompt', ae.pupil_answer, ae.answered_at, ae.partial_credit
		FROM answer_events ae
		JOIN users u ON u.id = ae.pupil_id
		JOIN interactive_questions iq ON iq.id = ae.question_id
		WHERE u.school_id = $1
		  AND ae.needs_teacher_mark = TRUE
		  AND ae.teacher_marked = FALSE
		ORDER BY ae.answered_at DESC
		LIMIT 50
	`, schoolID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeTeacherQueryFailed, err)
		return
	}
	defer rows.Close()

	type marking struct {
		ID            uuid.UUID       `json:"id"`
		PupilID       uuid.UUID       `json:"pupil_id"`
		PupilName     string          `json:"pupil_name"`
		QuestionID    uuid.UUID       `json:"question_id"`
		Prompt        string          `json:"prompt"`
		PupilAnswer   json.RawMessage `json:"pupil_answer"`
		AnsweredAt    time.Time       `json:"answered_at"`
		PartialCredit float64         `json:"partial_credit"`
	}
	var list []marking
	for rows.Next() {
		var m marking
		if rows.Scan(&m.ID, &m.PupilID, &m.PupilName, &m.QuestionID, &m.Prompt, &m.PupilAnswer, &m.AnsweredAt, &m.PartialCredit) == nil {
			list = append(list, m)
		}
	}
	if list == nil {
		list = []marking{}
	}
	c.JSON(http.StatusOK, gin.H{"markings": list})
}

func (h *Handler) SubmitMarking(c *gin.Context) {
	schoolID, _ := uuid.Parse(c.GetString("school_id"))
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidID, nil)
		return
	}

	var req struct {
		Correct  bool   `json:"correct"`
		Feedback string `json:"feedback"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}

	ctx := c.Request.Context()
	var pupilID uuid.UUID
	err = h.DB.QueryRow(ctx, `
		SELECT ae.pupil_id FROM answer_events ae
		JOIN users u ON u.id = ae.pupil_id
		WHERE ae.id = $1 AND u.school_id = $2 AND ae.needs_teacher_mark = TRUE
	`, eventID, schoolID).Scan(&pupilID)
	if err != nil {
		apperrors.Write(c, http.StatusNotFound, apperrors.CodeTeacherMarkingNotFound, nil)
		return
	}

	_, err = h.DB.Exec(ctx, `
		UPDATE answer_events SET
			teacher_marked = TRUE,
			teacher_mark_correct = $1,
			teacher_feedback = $2,
			is_correct = $1,
			partial_credit = CASE WHEN $1 THEN 1.0 ELSE 0.0 END
		WHERE id = $3
	`, req.Correct, req.Feedback, eventID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeTeacherMarkingFailed, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "marked"})
}
