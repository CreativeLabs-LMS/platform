package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maths-lms/backend/internal/apperrors"
	"github.com/maths-lms/backend/internal/assessment"
)

type mtcFactInput struct {
	FactorA        int  `json:"factor_a"`
	FactorB        int  `json:"factor_b"`
	IsCorrect      bool `json:"is_correct"`
	ResponseTimeMs *int `json:"response_time_ms"`
}

func (h *Handler) CompleteMTC(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	var req struct {
		SessionID         uuid.UUID      `json:"session_id"`
		YearGroup         int            `json:"year_group"`
		QuestionsTotal    int            `json:"questions_total"`
		QuestionsCorrect  int            `json:"questions_correct"`
		Results           []mtcFactInput `json:"results"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Results) == 0 {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}

	ctx := c.Request.Context()
	assessmentID := uuid.New()

	tx, err := h.DB.Begin(ctx)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeMTCSaveFailed, err)
		return
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO mtc_assessments (id, pupil_id, practice_session_id, year_group, questions_total, questions_correct)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, assessmentID, userID, req.SessionID, req.YearGroup, req.QuestionsTotal, req.QuestionsCorrect)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeMTCSaveFailed, err)
		return
	}

	for _, r := range req.Results {
		_, err = tx.Exec(ctx, `
			INSERT INTO mtc_fact_results (assessment_id, factor_a, factor_b, is_correct, response_time_ms)
			VALUES ($1, $2, $3, $4, $5)
		`, assessmentID, r.FactorA, r.FactorB, r.IsCorrect, r.ResponseTimeMs)
		if err != nil {
			apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeMTCSaveFailed, err)
			return
		}
	}

	_, _ = tx.Exec(ctx, `
		UPDATE practice_sessions SET completed_at = NOW(), questions_total = $2, questions_correct = $3
		WHERE id = $1 AND pupil_id = $4
	`, req.SessionID, req.QuestionsTotal, req.QuestionsCorrect, userID)

	if err := tx.Commit(ctx); err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeMTCSaveFailed, err)
		return
	}

	facts := make([]assessment.FactResult, len(req.Results))
	for i, r := range req.Results {
		facts[i] = assessment.FactResult{
			FactorA: r.FactorA, FactorB: r.FactorB,
			IsCorrect: r.IsCorrect, ResponseTimeMs: r.ResponseTimeMs,
		}
	}
	analysis := assessment.AnalyzeMTC(facts, req.YearGroup)

	c.JSON(http.StatusOK, gin.H{
		"assessment_id": assessmentID,
		"analysis":      analysis,
	})
}

func (h *Handler) loadMTCFacts(ctx context.Context, pupilID uuid.UUID, limit int) ([]assessment.FactResult, int, error) {
	rows, err := h.DB.Query(ctx, `
		SELECT fr.factor_a, fr.factor_b, fr.is_correct, fr.response_time_ms
		FROM mtc_fact_results fr
		JOIN mtc_assessments ma ON ma.id = fr.assessment_id
		WHERE ma.pupil_id = $1
		ORDER BY ma.completed_at DESC
		LIMIT $2
	`, pupilID, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var facts []assessment.FactResult
	for rows.Next() {
		var f assessment.FactResult
		if rows.Scan(&f.FactorA, &f.FactorB, &f.IsCorrect, &f.ResponseTimeMs) == nil {
			facts = append(facts, f)
		}
	}

	var yearGroup int
	_ = h.DB.QueryRow(ctx, `SELECT COALESCE(year_group, 3) FROM users WHERE id = $1`, pupilID).Scan(&yearGroup)
	return facts, yearGroup, nil
}

func (h *Handler) GetMTCProgress(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	ctx := c.Request.Context()

	type sessionSummary struct {
		ID                uuid.UUID `json:"id"`
		CompletedAt       time.Time `json:"completed_at"`
		QuestionsTotal    int       `json:"questions_total"`
		QuestionsCorrect  int       `json:"questions_correct"`
	}

	var latestID uuid.UUID
	var completedAt time.Time
	var questionsTotal, questionsCorrect int
	err := h.DB.QueryRow(ctx, `
		SELECT id, completed_at, questions_total, questions_correct
		FROM mtc_assessments WHERE pupil_id = $1
		ORDER BY completed_at DESC LIMIT 1
	`, userID).Scan(&latestID, &completedAt, &questionsTotal, &questionsCorrect)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"latest": nil, "latest_results": []mtcFactInput{}, "analysis": nil})
		return
	}
	latest := sessionSummary{
		ID: latestID, CompletedAt: completedAt,
		QuestionsTotal: questionsTotal, QuestionsCorrect: questionsCorrect,
	}

	rows, _ := h.DB.Query(ctx, `
		SELECT factor_a, factor_b, is_correct, response_time_ms
		FROM mtc_fact_results WHERE assessment_id = $1
	`, latest.ID)
	defer rows.Close()

	var latestResults []mtcFactInput
	for rows.Next() {
		var r mtcFactInput
		if rows.Scan(&r.FactorA, &r.FactorB, &r.IsCorrect, &r.ResponseTimeMs) == nil {
			latestResults = append(latestResults, r)
		}
	}

	facts, yearGroup, _ := h.loadMTCFacts(c.Request.Context(), userID, 200)
	analysis := assessment.AnalyzeMTC(facts, yearGroup)

	c.JSON(http.StatusOK, gin.H{
		"latest":         latest,
		"latest_results": latestResults,
		"analysis":       analysis,
	})
}

func (h *Handler) GetPupilMTCAssessment(c *gin.Context) {
	pupilID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidID, nil)
		return
	}

	ctx := c.Request.Context()
	facts, yearGroup, err := h.loadMTCFacts(c.Request.Context(), pupilID, 500)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeMTCQueryFailed, err)
		return
	}

	analysis := assessment.AnalyzeMTC(facts, yearGroup)

	rows, _ := h.DB.Query(ctx, `
		SELECT id, completed_at, questions_total, questions_correct
		FROM mtc_assessments WHERE pupil_id = $1
		ORDER BY completed_at DESC LIMIT 5
	`, pupilID)
	defer rows.Close()

	type sessionSummary struct {
		ID               uuid.UUID `json:"id"`
		CompletedAt      time.Time `json:"completed_at"`
		QuestionsTotal   int       `json:"questions_total"`
		QuestionsCorrect int       `json:"questions_correct"`
	}
	var sessions []sessionSummary
	for rows.Next() {
		var s sessionSummary
		if rows.Scan(&s.ID, &s.CompletedAt, &s.QuestionsTotal, &s.QuestionsCorrect) == nil {
			sessions = append(sessions, s)
		}
	}

	var latestResults []mtcFactInput
	if len(sessions) > 0 {
		r, _ := h.DB.Query(ctx, `
			SELECT factor_a, factor_b, is_correct, response_time_ms
			FROM mtc_fact_results WHERE assessment_id = $1
		`, sessions[0].ID)
		if r != nil {
			defer r.Close()
			for r.Next() {
				var f mtcFactInput
				if r.Scan(&f.FactorA, &f.FactorB, &f.IsCorrect, &f.ResponseTimeMs) == nil {
					latestResults = append(latestResults, f)
				}
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"sessions":       sessions,
		"latest_results": latestResults,
		"analysis":       analysis,
	})
}
