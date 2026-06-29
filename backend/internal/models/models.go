package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RolePupil      Role = "pupil"
	RoleTeacher    Role = "teacher"
	RoleSENCO      Role = "senco"
	RoleHead       Role = "headteacher"
	RoleITAdmin    Role = "it_admin"
)

type User struct {
	ID          uuid.UUID       `json:"id"`
	SchoolID    uuid.UUID       `json:"school_id"`
	Role        Role            `json:"role"`
	Username    string          `json:"username"`
	YearGroup   *int            `json:"year_group,omitempty"`
	ClassName   *string         `json:"class_name,omitempty"`
	DisplayName string          `json:"display_name"`
	SENDFlags   json.RawMessage `json:"send_flags"`
}

type CurriculumModule struct {
	ID           uuid.UUID `json:"id"`
	Strand       string    `json:"strand"`
	SubSkillKey  string    `json:"sub_skill_key"`
	YearGroup    int       `json:"year_group"`
	Title        string    `json:"title"`
	NCObjective  *string   `json:"nc_objective,omitempty"`
	CPAStage     *string   `json:"cpa_stage,omitempty"`
}

type InteractiveQuestion struct {
	ID                   uuid.UUID       `json:"id"`
	ModuleID             uuid.UUID       `json:"module_id"`
	DifficultyRating     int             `json:"difficulty_rating"`
	QuestionData         json.RawMessage `json:"question_data"`
	CorrectAnswerPayload json.RawMessage `json:"correct_answer_payload,omitempty"`
	ScaffoldingHints     json.RawMessage `json:"scaffolding_hints"`
	SubSkillKey          string          `json:"sub_skill_key,omitempty"`
}

type PupilSkillRating struct {
	SubSkillKey   string    `json:"sub_skill_key"`
	EMS           float64   `json:"ems"`
	NextReviewAt  *time.Time `json:"next_review_at,omitempty"`
	TotalAttempts int       `json:"total_attempts"`
	CorrectStreak int       `json:"correct_streak"`
}

type AnswerEvent struct {
	SessionID      uuid.UUID       `json:"session_id"`
	QuestionID     uuid.UUID       `json:"question_id"`
	PupilAnswer    json.RawMessage `json:"pupil_answer"`
	ResponseTimeMs int             `json:"response_time_ms"`
	HintsUsed      int             `json:"hints_used"`
}

type AnswerResult struct {
	IsCorrect      bool            `json:"is_correct"`
	PartialCredit  float64         `json:"partial_credit"`
	EMSDelta       float64         `json:"ems_delta"`
	NewEMS         float64         `json:"new_ems"`
	Feedback       Feedback        `json:"feedback"`
	NextQuestionID *uuid.UUID      `json:"next_question_id,omitempty"`
	Scaffolding    *string         `json:"scaffolding,omitempty"`
}

type Feedback struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

type QueueItem struct {
	QuestionID uuid.UUID `json:"question_id"`
	Position   int       `json:"position"`
}

type SessionQueue struct {
	SessionID        uuid.UUID   `json:"session_id"`
	Items            []QueueItem `json:"items"`
	Total            int         `json:"total"`
	Continuous       bool        `json:"continuous,omitempty"`
	Mode             string      `json:"mode,omitempty"`
	TimeLimitSeconds int         `json:"time_limit_seconds,omitempty"`
	Label            string      `json:"label,omitempty"`
}

type TeacherAlert struct {
	ID          uuid.UUID `json:"id"`
	PupilID     uuid.UUID `json:"pupil_id"`
	PupilName   string    `json:"pupil_name"`
	SubSkillKey string    `json:"sub_skill_key"`
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"created_at"`
}

type ClassOverviewRow struct {
	SubSkillKey    string  `json:"sub_skill_key"`
	SubSkillTitle  string  `json:"sub_skill_title"`
	ClassAvgEMS    float64 `json:"class_avg_ems"`
	StrugglingCount int    `json:"struggling_count"`
	MasteredCount  int     `json:"mastered_count"`
}

type PupilBadge struct {
	SubSkillKey string    `json:"sub_skill_key"`
	Title       string    `json:"title"`
	EarnedAt    time.Time `json:"earned_at"`
}

type MasteryLevel string

const (
	MasteryWorkingTowards MasteryLevel = "Working towards"
	MasteryDeveloping     MasteryLevel = "Developing"
	MasterySecure         MasteryLevel = "Secure"
	MasteryMastered       MasteryLevel = "Mastered"
)

func EMSLevel(ems float64) MasteryLevel {
	switch {
	case ems < 0.4:
		return MasteryWorkingTowards
	case ems < 0.7:
		return MasteryDeveloping
	case ems < 0.9:
		return MasterySecure
	default:
		return MasteryMastered
	}
}
