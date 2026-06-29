package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/maths-lms/backend/internal/apperrors"
	"github.com/maths-lms/backend/internal/adaptive"
	"github.com/maths-lms/backend/internal/auth"
	"github.com/maths-lms/backend/internal/models"
	"github.com/maths-lms/backend/internal/validation"
)

type Handler struct {
	DB       *pgxpool.Pool
	Auth     *auth.Service
	Adaptive *adaptive.Service
}

func writeAuthError(c *gin.Context, err error) {
	status := http.StatusUnauthorized
	code := apperrors.CodeAuthInvalidCreds
	if err == auth.ErrAccountLocked {
		status = http.StatusLocked
		code = apperrors.CodeAuthAccountLocked
	}
	apperrors.Write(c, status, code, err)
}

func (h *Handler) ListSchools(c *gin.Context) {
	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT id, name, slug, local_authority FROM schools ORDER BY name
	`)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeSchoolsLoadFailed, err)
		return
	}
	defer rows.Close()

	type school struct {
		ID             uuid.UUID `json:"id"`
		Name           string    `json:"name"`
		Slug           string    `json:"slug"`
		LocalAuthority *string   `json:"local_authority,omitempty"`
	}
	var schools []school
	for rows.Next() {
		var s school
		if rows.Scan(&s.ID, &s.Name, &s.Slug, &s.LocalAuthority) == nil {
			schools = append(schools, s)
		}
	}
	if schools == nil {
		schools = []school{}
	}
	c.JSON(http.StatusOK, gin.H{"schools": schools})
}

func (h *Handler) PupilLogin(c *gin.Context) {
	var req struct {
		SchoolID string `json:"school_id" binding:"required"`
		Username string `json:"username" binding:"required"`
		PIN      string `json:"pin" binding:"required,len=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAuthPinRequired, err)
		return
	}
	schoolID, err := uuid.Parse(req.SchoolID)
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAuthInvalidSchool, nil)
		return
	}
	token, user, err := h.Auth.PupilLogin(c.Request.Context(), schoolID, req.Username, req.PIN)
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
}

func (h *Handler) StaffLogin(c *gin.Context) {
	var req struct {
		SchoolID string `json:"school_id" binding:"required"`
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAuthPasswordRequired, err)
		return
	}
	schoolID, err := uuid.Parse(req.SchoolID)
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAuthInvalidSchool, nil)
		return
	}
	access, refresh, user, err := h.Auth.StaffLogin(c.Request.Context(), schoolID, req.Username, req.Password)
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": access, "refresh_token": refresh, "user": user})
}

func (h *Handler) Refresh(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAuthRefreshInvalid, nil)
		return
	}
	token, err := h.Auth.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodeAuthRefreshInvalid, nil)
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *Handler) Logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.RefreshToken != "" {
		_ = h.Auth.Logout(c.Request.Context(), req.RefreshToken)
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) GetQueue(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	ctx := c.Request.Context()

	strand := c.Query("strand")
	subSkillKey := c.Query("sub_skill_key")
	mode := c.Query("mode")
	forceNew := c.Query("refresh") == "true" || strand != "" || subSkillKey != "" || mode == "mtc"

	var queueOpts *adaptive.QueueOptions
	if strand != "" || subSkillKey != "" || mode != "" {
		queueOpts = &adaptive.QueueOptions{Strand: strand, SubSkillKey: subSkillKey, Mode: mode}
	}

	length, _ := h.Adaptive.GetQueueLength(ctx, userID)
	var sessionID uuid.UUID
	var questionIDs []uuid.UUID

	if forceNew {
		_ = h.Adaptive.ClearQueue(ctx, userID)
		length = 0
	}

	if length == 0 {
		var yearGroup int
		_ = h.DB.QueryRow(ctx, `SELECT COALESCE(year_group, 3) FROM users WHERE id = $1`, userID).Scan(&yearGroup)
		sid, ids, err := h.Adaptive.GenerateQueue(ctx, userID, yearGroup, queueOpts)
		if err != nil {
			apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeSessionQueueFailed, err)
			return
		}
		sessionID = sid
		questionIDs = ids
	} else {
		sid, err := h.Adaptive.GetSessionID(ctx, userID)
		if err != nil {
			var yearGroup int
			_ = h.DB.QueryRow(ctx, `SELECT COALESCE(year_group, 3) FROM users WHERE id = $1`, userID).Scan(&yearGroup)
			sessionID, questionIDs, err = h.Adaptive.GenerateQueue(ctx, userID, yearGroup, queueOpts)
			if err != nil {
				apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeSessionQueueFailed, err)
				return
			}
		} else {
			sessionID = *sid
			questionIDs, _ = h.Adaptive.PeekQueue(ctx, userID)
		}
	}

	items := make([]models.QueueItem, 0)
	if mode == "mtc" {
		for i, qid := range questionIDs {
			items = append(items, models.QueueItem{QuestionID: qid, Position: i + 1})
		}
	} else if len(questionIDs) > 0 {
		items = append(items, models.QueueItem{QuestionID: questionIDs[0], Position: 1})
	}

	resp := models.SessionQueue{
		SessionID: sessionID,
		Items:     items,
	}
	if mode == "mtc" {
		resp.Total = len(questionIDs)
		var yearGroup int
		_ = h.DB.QueryRow(ctx, `SELECT COALESCE(year_group, 4) FROM users WHERE id = $1`, userID).Scan(&yearGroup)
		cfg := adaptive.MTCConfigForYear(yearGroup)
		resp.Mode = "mtc"
		resp.TimeLimitSeconds = cfg.TimeLimitSeconds
		resp.Label = cfg.Label
	} else {
		resp.Continuous = true
		resp.Total = 0
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) SubmitAnswer(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	var req models.AnswerEvent
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}

	ctx := c.Request.Context()
	var uiComponent string
	var correctPayload json.RawMessage
	var hints json.RawMessage

	err := h.DB.QueryRow(ctx, `
		SELECT question_data->>'ui_component', correct_answer_payload, scaffolding_hints
		FROM interactive_questions WHERE id = $1
	`, req.QuestionID).Scan(&uiComponent, &correctPayload, &hints)
	if err != nil {
		apperrors.Write(c, http.StatusNotFound, apperrors.CodeSessionQuestionNotFound, nil)
		return
	}

	result := validation.ValidateAnswer(uiComponent, req.PupilAnswer, correctPayload, req.HintsUsed)
	isCorrect := result.IsCorrect || result.PartialCredit >= 0.5

	newEMS, delta, err := h.Adaptive.ProcessAnswerEvent(
		ctx, userID, req.QuestionID, req.SessionID,
		result.IsCorrect, result.PartialCredit, req.ResponseTimeMs, req.HintsUsed,
	)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeSessionProcessFailed, err)
		return
	}

	_, _ = h.DB.Exec(ctx, `
		INSERT INTO answer_events (pupil_id, question_id, session_id, is_correct, partial_credit, response_time_ms, hints_used, pupil_answer, needs_teacher_mark)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, userID, req.QuestionID, req.SessionID, result.IsCorrect, result.PartialCredit, req.ResponseTimeMs, req.HintsUsed, req.PupilAnswer,
		uiComponent == "ExplainMistake" && !result.IsCorrect)

	if isCorrect {
		_, _ = h.DB.Exec(ctx, `
			UPDATE practice_sessions SET questions_correct = questions_correct + 1 WHERE id = $1
		`, req.SessionID)
	}

	var nextID *uuid.UUID
	_ = h.Adaptive.PopNextQuestion(ctx, userID)

	var yearGroup int
	_ = h.DB.QueryRow(ctx, `SELECT COALESCE(year_group, 3) FROM users WHERE id = $1`, userID).Scan(&yearGroup)
	queueOpts := h.Adaptive.GetQueueOptions(ctx, userID)
	_ = h.Adaptive.RefillQueueIfNeeded(ctx, userID, yearGroup, queueOpts)

	next, _ := h.Adaptive.PeekNextQuestion(ctx, userID)
	if next != nil {
		nextID = next
	} else if queueOpts != nil && queueOpts.Mode == "mtc" {
		_, _ = h.DB.Exec(ctx, `UPDATE practice_sessions SET completed_at = NOW() WHERE id = $1`, req.SessionID)
	}

	resp := models.AnswerResult{
		IsCorrect:     result.IsCorrect,
		PartialCredit: result.PartialCredit,
		EMSDelta:      delta,
		NewEMS:        newEMS,
		Feedback:      models.Feedback{Message: result.Message, Type: result.FeedbackType},
		NextQuestionID: nextID,
	}
	if result.FeedbackType == "scaffold" {
		resp.Scaffolding = &result.Message
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) SessionHistory(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT id, started_at, completed_at, questions_total, questions_correct
		FROM practice_sessions
		WHERE pupil_id = $1 AND started_at > NOW() - INTERVAL '7 days'
		ORDER BY started_at DESC LIMIT 7
	`, userID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeSessionQueryFailed, err)
		return
	}
	defer rows.Close()

	type session struct {
		ID               uuid.UUID  `json:"id"`
		StartedAt        time.Time  `json:"started_at"`
		CompletedAt      *time.Time `json:"completed_at,omitempty"`
		QuestionsTotal   int        `json:"questions_total"`
		QuestionsCorrect int        `json:"questions_correct"`
	}
	var sessions []session
	for rows.Next() {
		var s session
		if rows.Scan(&s.ID, &s.StartedAt, &s.CompletedAt, &s.QuestionsTotal, &s.QuestionsCorrect) == nil {
			sessions = append(sessions, s)
		}
	}
	c.JSON(http.StatusOK, gin.H{"sessions": sessions})
}

func (h *Handler) ListModules(c *gin.Context) {
	query := `SELECT id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage FROM curriculum_modules WHERE 1=1`
	args := []interface{}{}
	argN := 1

	if yg := c.Query("year_group"); yg != "" {
		query += ` AND year_group = $` + strconv.Itoa(argN)
		args = append(args, yg)
		argN++
	}
	if strand := c.Query("strand"); strand != "" {
		query += ` AND strand = $` + strconv.Itoa(argN)
		args = append(args, strand)
	}

	rows, err := h.DB.Query(c.Request.Context(), query, args...)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeSessionQueryFailed, err)
		return
	}
	defer rows.Close()

	var modules []models.CurriculumModule
	for rows.Next() {
		var m models.CurriculumModule
		if rows.Scan(&m.ID, &m.Strand, &m.SubSkillKey, &m.YearGroup, &m.Title, &m.NCObjective, &m.CPAStage) == nil {
			modules = append(modules, m)
		}
	}
	if modules == nil {
		modules = []models.CurriculumModule{}
	}
	c.JSON(http.StatusOK, gin.H{"modules": modules})
}

func (h *Handler) GetModule(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}
	var m models.CurriculumModule
	err = h.DB.QueryRow(c.Request.Context(), `
		SELECT id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage
		FROM curriculum_modules WHERE id = $1
	`, id).Scan(&m.ID, &m.Strand, &m.SubSkillKey, &m.YearGroup, &m.Title, &m.NCObjective, &m.CPAStage)
	if err != nil {
		apperrors.Write(c, http.StatusNotFound, apperrors.CodeSessionNotFound, nil)
		return
	}
	c.JSON(http.StatusOK, m)
}

func (h *Handler) GetQuestion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}
	var q models.InteractiveQuestion
	err = h.DB.QueryRow(c.Request.Context(), `
		SELECT iq.id, iq.module_id, iq.difficulty_rating, iq.question_data,
		       COALESCE(iq.scaffolding_hints, '[]'::jsonb), cm.sub_skill_key
		FROM interactive_questions iq
		JOIN curriculum_modules cm ON cm.id = iq.module_id
		WHERE iq.id = $1
	`, id).Scan(&q.ID, &q.ModuleID, &q.DifficultyRating, &q.QuestionData, &q.ScaffoldingHints, &q.SubSkillKey)
	if err != nil {
		apperrors.Write(c, http.StatusNotFound, apperrors.CodeSessionNotFound, nil)
		return
	}
	c.JSON(http.StatusOK, q)
}

func (h *Handler) GetSkills(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT psr.sub_skill_key, psr.ems::float8, psr.next_review_at, psr.total_attempts, psr.correct_streak,
		       cm.title
		FROM pupil_skill_ratings psr
		LEFT JOIN curriculum_modules cm ON cm.sub_skill_key = psr.sub_skill_key
		WHERE psr.pupil_id = $1
		ORDER BY psr.ems ASC
	`, userID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeSessionQueryFailed, err)
		return
	}
	defer rows.Close()

	type skillView struct {
		models.PupilSkillRating
		Title       string             `json:"title,omitempty"`
		MasteryLevel models.MasteryLevel `json:"mastery_level"`
	}
	var skills []skillView
	for rows.Next() {
		var s skillView
		var title *string
		if rows.Scan(&s.SubSkillKey, &s.EMS, &s.NextReviewAt, &s.TotalAttempts, &s.CorrectStreak, &title) == nil {
			if title != nil {
				s.Title = *title
			}
			s.MasteryLevel = models.EMSLevel(s.EMS)
			skills = append(skills, s)
		}
	}
	if skills == nil {
		skills = []skillView{}
	}
	c.JSON(http.StatusOK, gin.H{"skills": skills})
}

func (h *Handler) GetBadges(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT pb.sub_skill_key, COALESCE(cm.title, pb.sub_skill_key), pb.earned_at
		FROM pupil_badges pb
		LEFT JOIN curriculum_modules cm ON cm.sub_skill_key = pb.sub_skill_key
		WHERE pb.pupil_id = $1
		ORDER BY pb.earned_at DESC
	`, userID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeSessionQueryFailed, err)
		return
	}
	defer rows.Close()

	var badges []models.PupilBadge
	for rows.Next() {
		var b models.PupilBadge
		if rows.Scan(&b.SubSkillKey, &b.Title, &b.EarnedAt) == nil {
			badges = append(badges, b)
		}
	}
	if badges == nil {
		badges = []models.PupilBadge{}
	}
	c.JSON(http.StatusOK, gin.H{"badges": badges})
}

func (h *Handler) ClassOverview(c *gin.Context) {
	schoolID, _ := uuid.Parse(c.GetString("school_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	className := c.Query("class_name")
	if className == "" {
		var cn *string
		_ = h.DB.QueryRow(c.Request.Context(), `
			SELECT class_name FROM users WHERE id = $1 AND school_id = $2
		`, userID, schoolID).Scan(&cn)
		if cn != nil && *cn != "" {
			className = *cn
		} else {
			className = "Butterflies"
		}
	}

	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT cm.sub_skill_key, COALESCE(cm.title, cm.sub_skill_key),
		       COALESCE(AVG(psr.ems), 0)::float8,
		       COUNT(*) FILTER (WHERE psr.ems < 0.5),
		       COUNT(*) FILTER (WHERE psr.ems >= 0.8)
		FROM curriculum_modules cm
		CROSS JOIN users u
		LEFT JOIN pupil_skill_ratings psr ON psr.sub_skill_key = cm.sub_skill_key AND psr.pupil_id = u.id
		WHERE u.school_id = $1 AND u.role = 'pupil' AND u.class_name = $2
		GROUP BY cm.sub_skill_key, cm.title
		HAVING COUNT(psr.id) > 0 OR cm.year_group <= 4
		ORDER BY AVG(psr.ems) ASC NULLS FIRST
		LIMIT 20
	`, schoolID, className)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeSessionQueryFailed, err)
		return
	}
	defer rows.Close()

	var overview []models.ClassOverviewRow
	for rows.Next() {
		var row models.ClassOverviewRow
		if rows.Scan(&row.SubSkillKey, &row.SubSkillTitle, &row.ClassAvgEMS, &row.StrugglingCount, &row.MasteredCount) == nil {
			overview = append(overview, row)
		}
	}
	if overview == nil {
		overview = []models.ClassOverviewRow{}
	}
	c.JSON(http.StatusOK, gin.H{"class_name": className, "overview": overview})
}

func (h *Handler) PupilDetail(c *gin.Context) {
	pupilID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}

	var user models.User
	err = h.DB.QueryRow(c.Request.Context(), `
		SELECT id, school_id, role, username, year_group, class_name, display_name, send_flags
		FROM users WHERE id = $1 AND role = 'pupil'
	`, pupilID).Scan(&user.ID, &user.SchoolID, &user.Role, &user.Username, &user.YearGroup, &user.ClassName, &user.DisplayName, &user.SENDFlags)
	if err != nil {
		apperrors.Write(c, http.StatusNotFound, apperrors.CodeTeacherPupilNotFound, nil)
		return
	}

	rows, _ := h.DB.Query(c.Request.Context(), `
		SELECT psr.sub_skill_key, psr.ems::float8, psr.total_attempts, psr.correct_streak, cm.title
		FROM pupil_skill_ratings psr
		LEFT JOIN curriculum_modules cm ON cm.sub_skill_key = psr.sub_skill_key
		WHERE psr.pupil_id = $1
	`, pupilID)
	defer rows.Close()

	type skillView struct {
		SubSkillKey   string              `json:"sub_skill_key"`
		Title         string              `json:"title"`
		EMS           float64             `json:"ems"`
		MasteryLevel  models.MasteryLevel `json:"mastery_level"`
		TotalAttempts int                 `json:"total_attempts"`
		CorrectStreak int                 `json:"correct_streak"`
	}
	var skills []skillView
	for rows.Next() {
		var s skillView
		var title *string
		if rows.Scan(&s.SubSkillKey, &s.EMS, &s.TotalAttempts, &s.CorrectStreak, &title) == nil {
			if title != nil {
				s.Title = *title
			}
			s.MasteryLevel = models.EMSLevel(s.EMS)
			skills = append(skills, s)
		}
	}

	c.JSON(http.StatusOK, gin.H{"pupil": user, "skills": skills})
}

func (h *Handler) TeacherAlerts(c *gin.Context) {
	schoolID, _ := uuid.Parse(c.GetString("school_id"))
	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT ta.id, ta.pupil_id, u.display_name, ta.sub_skill_key, ta.message, ta.created_at
		FROM teacher_alerts ta
		JOIN users u ON u.id = ta.pupil_id
		WHERE u.school_id = $1 AND ta.acknowledged = FALSE
		ORDER BY ta.created_at DESC
	`, schoolID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeSessionQueryFailed, err)
		return
	}
	defer rows.Close()

	var alerts []models.TeacherAlert
	for rows.Next() {
		var a models.TeacherAlert
		if rows.Scan(&a.ID, &a.PupilID, &a.PupilName, &a.SubSkillKey, &a.Message, &a.CreatedAt) == nil {
			alerts = append(alerts, a)
		}
	}
	if alerts == nil {
		alerts = []models.TeacherAlert{}
	}
	c.JSON(http.StatusOK, gin.H{"alerts": alerts})
}

func (h *Handler) TeacherAssign(c *gin.Context) {
	var req struct {
		PupilID      string `json:"pupil_id" binding:"required"`
		SubSkillKey  string `json:"sub_skill_key"`
		AssessmentID string `json:"assessment_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}
	pupilID, err := uuid.Parse(req.PupilID)
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeTeacherAssignInvalid, nil)
		return
	}
	ctx := c.Request.Context()
	var yearGroup int
	_ = h.DB.QueryRow(ctx, `SELECT COALESCE(year_group, 3) FROM users WHERE id = $1`, pupilID).Scan(&yearGroup)

	if req.AssessmentID != "" {
		assessmentID, err := uuid.Parse(req.AssessmentID)
		if err != nil {
			apperrors.Write(c, http.StatusBadRequest, apperrors.CodeTeacherAssignInvalid, nil)
			return
		}
		var questionIDs []uuid.UUID
		err = h.DB.QueryRow(ctx, `SELECT question_ids FROM assessments WHERE id = $1`, assessmentID).Scan(&questionIDs)
		if err != nil {
			apperrors.Write(c, http.StatusNotFound, apperrors.CodeAssessmentNotFound, nil)
			return
		}
		sessionID, err := h.Adaptive.AssignFixedQueue(ctx, pupilID, questionIDs)
		if err != nil {
			apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeTeacherAssignFailed, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "assigned", "session_id": sessionID, "type": "assessment"})
		return
	}

	opts := &adaptive.QueueOptions{}
	if req.SubSkillKey != "" {
		opts.SubSkillKey = req.SubSkillKey
	}
	_ = h.Adaptive.ClearQueue(ctx, pupilID)
	sessionID, _, err := h.Adaptive.GenerateQueue(ctx, pupilID, yearGroup, opts)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeTeacherAssignFailed, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "assigned", "session_id": sessionID, "sub_skill_key": req.SubSkillKey})
}

func (h *Handler) BulkImportUsers(c *gin.Context) {
	var req struct {
		Users []struct {
			Username    string `json:"username"`
			DisplayName string `json:"display_name"`
			Role        string `json:"role"`
			YearGroup   *int   `json:"year_group"`
			ClassName   string `json:"class_name"`
			PIN         string `json:"pin"`
			Password    string `json:"password"`
		} `json:"users"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}

	schoolID, _ := uuid.Parse(c.GetString("school_id"))
	ctx := c.Request.Context()
	imported := 0

	for _, u := range req.Users {
		var pinHash, passHash *string
		if u.Role == "pupil" && u.PIN != "" {
			h, err := auth.HashPIN(u.PIN)
			if err != nil {
				continue
			}
			pinHash = &h
		} else if u.Password != "" {
			h, err := auth.HashPassword(u.Password)
			if err != nil {
				continue
			}
			passHash = &h
		}

		_, err := h.DB.Exec(ctx, `
			INSERT INTO users (school_id, role, username, display_name, year_group, class_name, pin_hash, password_hash)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (school_id, username) DO NOTHING
		`, schoolID, u.Role, u.Username, u.DisplayName, u.YearGroup, u.ClassName, pinHash, passHash)
		if err == nil {
			imported++
		}
	}
	c.JSON(http.StatusOK, gin.H{"imported": imported})
}

func (h *Handler) DeleteUser(c *gin.Context) {
	schoolID, ok := h.schoolID(c)
	if !ok {
		apperrors.Write(c, http.StatusUnauthorized, apperrors.CodeAuthUnauthorized, nil)
		return
	}
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}
	_, err = h.DB.Exec(c.Request.Context(), `DELETE FROM users WHERE id = $1 AND school_id = $2`, userID, schoolID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeAdminDeleteFailed, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ExportData(c *gin.Context) {
	schoolID, _ := uuid.Parse(c.GetString("school_id"))
	ctx := c.Request.Context()

	users := []map[string]interface{}{}
	rows, _ := h.DB.Query(ctx, `
		SELECT id, username, role, display_name, year_group, class_name, created_at
		FROM users WHERE school_id = $1
	`, schoolID)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			var username, role, displayName string
			var yearGroup *int
			var className *string
			var createdAt time.Time
			if rows.Scan(&id, &username, &role, &displayName, &yearGroup, &className, &createdAt) == nil {
				users = append(users, map[string]interface{}{
					"id": id, "username": username, "role": role,
					"display_name": displayName, "year_group": yearGroup,
					"class_name": className, "created_at": createdAt,
				})
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"school_id": schoolID,
		"exported_at": time.Now(),
		"users": users,
	})
}

func (h *Handler) Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) Readyz(c *gin.Context) {
	if err := h.DB.Ping(c.Request.Context()); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready", "db": false})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready", "db": true})
}

func (h *Handler) GetMe(c *gin.Context) {
	userID, _ := uuid.Parse(c.GetString("user_id"))
	var user models.User
	err := h.DB.QueryRow(c.Request.Context(), `
		SELECT id, school_id, role, username, year_group, class_name, display_name, send_flags
		FROM users WHERE id = $1
	`, userID).Scan(&user.ID, &user.SchoolID, &user.Role, &user.Username, &user.YearGroup, &user.ClassName, &user.DisplayName, &user.SENDFlags)
	if err != nil {
		apperrors.Write(c, http.StatusNotFound, apperrors.CodeSessionNotFound, nil)
		return
	}
	c.JSON(http.StatusOK, user)
}
