package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/maths-lms/backend/internal/apperrors"
	"github.com/maths-lms/backend/internal/models"
)

func (h *Handler) ListInterventionGroups(c *gin.Context) {
	schoolID, _ := uuid.Parse(c.GetString("school_id"))
	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT ig.id, ig.name, ig.target_year_group, ig.sub_skill_keys,
		       (SELECT COUNT(*)::int FROM intervention_group_members m WHERE m.group_id = ig.id)
		FROM intervention_groups ig WHERE ig.school_id = $1 ORDER BY ig.name
	`, schoolID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeInterventionQueryFailed, err)
		return
	}
	defer rows.Close()

	type group struct {
		ID              uuid.UUID `json:"id"`
		Name            string    `json:"name"`
		TargetYearGroup *int      `json:"target_year_group,omitempty"`
		SubSkillKeys    []string  `json:"sub_skill_keys"`
		MemberCount     int       `json:"member_count"`
	}
	var list []group
	for rows.Next() {
		var g group
		if rows.Scan(&g.ID, &g.Name, &g.TargetYearGroup, &g.SubSkillKeys, &g.MemberCount) == nil {
			list = append(list, g)
		}
	}
	if list == nil {
		list = []group{}
	}
	c.JSON(http.StatusOK, gin.H{"groups": list})
}

func (h *Handler) CreateInterventionGroup(c *gin.Context) {
	schoolID, _ := uuid.Parse(c.GetString("school_id"))
	var req struct {
		Name            string   `json:"name" binding:"required"`
		TargetYearGroup *int     `json:"target_year_group"`
		SubSkillKeys    []string `json:"sub_skill_keys"`
		PupilIDs        []string `json:"pupil_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}
	var id uuid.UUID
	err := h.DB.QueryRow(c.Request.Context(), `
		INSERT INTO intervention_groups (school_id, name, target_year_group, sub_skill_keys)
		VALUES ($1, $2, $3, $4) RETURNING id
	`, schoolID, req.Name, req.TargetYearGroup, req.SubSkillKeys).Scan(&id)
	if err != nil {
		apperrors.Write(c, http.StatusConflict, apperrors.CodeInterventionGroupExists, nil)
		return
	}
	for _, pid := range req.PupilIDs {
		pupilID, err := uuid.Parse(pid)
		if err != nil {
			continue
		}
		_, _ = h.DB.Exec(c.Request.Context(), `
			INSERT INTO intervention_group_members (group_id, pupil_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, id, pupilID)
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *Handler) UpdateSendFlags(c *gin.Context) {
	pupilID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeAdminInvalidID, nil)
		return
	}
	var req struct {
		Dyslexia      bool `json:"dyslexia"`
		HighContrast  bool `json:"high_contrast"`
		LargeTargets  bool `json:"large_targets"`
		TextToSpeech  bool `json:"text_to_speech"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Write(c, http.StatusBadRequest, apperrors.CodeSessionInvalidPayload, nil)
		return
	}
	flags, _ := json.Marshal(map[string]bool{
		"dyslexia": req.Dyslexia, "high_contrast": req.HighContrast,
		"large_targets": req.LargeTargets, "text_to_speech": req.TextToSpeech,
	})
	_, err = h.DB.Exec(c.Request.Context(), `
		UPDATE users SET send_flags = $1::jsonb WHERE id = $2 AND role = 'pupil'
	`, flags, pupilID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeInterventionUpdateFailed, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

func (h *Handler) SchoolOverview(c *gin.Context) {
	if c.GetString("role") != string(models.RoleHead) {
		apperrors.Write(c, http.StatusForbidden, apperrors.CodeTeacherHeadOnly, nil)
		return
	}
	schoolID, _ := uuid.Parse(c.GetString("school_id"))
	rows, err := h.DB.Query(c.Request.Context(), `
		SELECT cm.sub_skill_key, COALESCE(cm.title, cm.sub_skill_key),
		       COALESCE(AVG(psr.ems), 0)::float8,
		       COUNT(*) FILTER (WHERE psr.ems < 0.5),
		       COUNT(*) FILTER (WHERE psr.ems >= 0.8)
		FROM curriculum_modules cm
		CROSS JOIN users u
		LEFT JOIN pupil_skill_ratings psr ON psr.sub_skill_key = cm.sub_skill_key AND psr.pupil_id = u.id
		WHERE u.school_id = $1 AND u.role = 'pupil'
		GROUP BY cm.sub_skill_key, cm.title
		HAVING COUNT(psr.id) > 0
		ORDER BY AVG(psr.ems) ASC NULLS FIRST
		LIMIT 30
	`, schoolID)
	if err != nil {
		apperrors.Write(c, http.StatusInternalServerError, apperrors.CodeInterventionQueryFailed, err)
		return
	}
	defer rows.Close()

	type row struct {
		SubSkillKey     string  `json:"sub_skill_key"`
		SubSkillTitle   string  `json:"sub_skill_title"`
		SchoolAvgEMS    float64 `json:"school_avg_ems"`
		StrugglingCount int     `json:"struggling_count"`
		MasteredCount   int     `json:"mastered_count"`
	}
	var overview []row
	for rows.Next() {
		var r row
		if rows.Scan(&r.SubSkillKey, &r.SubSkillTitle, &r.SchoolAvgEMS, &r.StrugglingCount, &r.MasteredCount) == nil {
			overview = append(overview, r)
		}
	}
	if overview == nil {
		overview = []row{}
	}
	c.JSON(http.StatusOK, gin.H{"overview": overview})
}
