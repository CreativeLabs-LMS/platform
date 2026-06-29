package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maths-lms/backend/internal/apperrors"
)

func (h *Handler) ListAssessments(c *gin.Context) {
	schoolID, _ := uuid.Parse(c.GetString("school_id"))

	query := `
		SELECT a.id, a.title, a.type, a.year_group, a.time_limit_minutes,
		       COALESCE(array_length(a.question_ids, 1), 0), a.available_from, a.available_until
		FROM assessments a
		WHERE a.school_id = $1 AND (a.available_from IS NULL OR a.available_from <= NOW())
		  AND (a.available_until IS NULL OR a.available_until >= NOW())
		ORDER BY a.year_group, a.title`

	rows, err := h.DB.Query(c.Request.Context(), query, schoolID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAssessmentQueryFailed, err)
		return
	}
	defer rows.Close()

	type assessment struct {
		ID               uuid.UUID  `json:"id"`
		Title            string     `json:"title"`
		Type             string     `json:"type"`
		YearGroup        int        `json:"year_group"`
		TimeLimitMinutes *int       `json:"time_limit_minutes,omitempty"`
		QuestionCount    int        `json:"question_count"`
		AvailableFrom    *time.Time `json:"available_from,omitempty"`
		AvailableUntil   *time.Time `json:"available_until,omitempty"`
	}
	var list []assessment
	for rows.Next() {
		var a assessment
		if rows.Scan(&a.ID, &a.Title, &a.Type, &a.YearGroup, &a.TimeLimitMinutes, &a.QuestionCount, &a.AvailableFrom, &a.AvailableUntil) == nil {
			list = append(list, a)
		}
	}
	if list == nil {
		list = []assessment{}
	}
	c.JSON(http.StatusOK, gin.H{"assessments": list})
}

func (h *Handler) StartAssessment(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	assessmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}

	ctx := c.Request.Context()
	var questionIDs []uuid.UUID
	var timeLimit *int
	var title string
	err = h.DB.QueryRow(ctx, `
		SELECT title, question_ids, time_limit_minutes FROM assessments
		WHERE id = $1 AND (available_from IS NULL OR available_from <= NOW())
		  AND (available_until IS NULL OR available_until >= NOW())
	`, assessmentID).Scan(&title, &questionIDs, &timeLimit)
	if err != nil {
		apperrors.Write(c, http.StatusNotFound, apperrors.CodeAssessmentNotFound, nil)
		return
	}

	sessionID, err := h.Adaptive.AssignFixedQueue(ctx, userID, questionIDs)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAssessmentStartFailed, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id":         sessionID,
		"title":              title,
		"question_count":     len(questionIDs),
		"time_limit_minutes": timeLimit,
	})
}
