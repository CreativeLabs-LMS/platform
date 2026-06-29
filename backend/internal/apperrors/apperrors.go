package apperrors

import (
	"log/slog"

	"github.com/gin-gonic/gin"
)

// Code is a stable identifier users can quote when reporting issues (e.g. LMS-ADM-012).
type Code string

const (
	// Auth & session
	CodeAuthMissingToken    Code = "LMS-AUTH-001"
	CodeAuthInvalidToken    Code = "LMS-AUTH-002"
	CodeAuthForbidden       Code = "LMS-AUTH-003"
	CodeAuthRateLimited     Code = "LMS-AUTH-004"
	CodeAuthInvalidSchool   Code = "LMS-AUTH-005"
	CodeAuthInvalidCreds    Code = "LMS-AUTH-006"
	CodeAuthAccountLocked   Code = "LMS-AUTH-007"
	CodeAuthRefreshInvalid  Code = "LMS-AUTH-008"
	CodeAuthUnauthorized    Code = "LMS-AUTH-009"
	CodeAuthInvalidPayload  Code = "LMS-AUTH-010"
	CodeAuthPinRequired     Code = "LMS-AUTH-011"
	CodeAuthPasswordRequired Code = "LMS-AUTH-012"

	// Schools & public
	CodeSchoolsLoadFailed Code = "LMS-SCH-001"

	// Practice / session
	CodeSessionInvalidPayload   Code = "LMS-SES-001"
	CodeSessionQuestionNotFound Code = "LMS-SES-002"
	CodeSessionProcessFailed    Code = "LMS-SES-003"
	CodeSessionQueueFailed      Code = "LMS-SES-004"
	CodeSessionQueryFailed      Code = "LMS-SES-005"
	CodeSessionNotFound         Code = "LMS-SES-006"

	// Teacher
	CodeTeacherQueryFailed    Code = "LMS-TCH-001"
	CodeTeacherPupilNotFound  Code = "LMS-TCH-002"
	CodeTeacherAssignInvalid   Code = "LMS-TCH-003"
	CodeTeacherAssignFailed    Code = "LMS-TCH-004"
	CodeTeacherMarkingNotFound Code = "LMS-TCH-005"
	CodeTeacherMarkingFailed   Code = "LMS-TCH-006"
	CodeTeacherHeadOnly        Code = "LMS-TCH-007"

	// Admin
	CodeAdminUnauthorized       Code = "LMS-ADM-001"
	CodeAdminInvalidID          Code = "LMS-ADM-002"
	CodeAdminInvalidPayload     Code = "LMS-ADM-003"
	CodeAdminQueryFailed        Code = "LMS-ADM-004"
	CodeAdminNotFound           Code = "LMS-ADM-005"
	CodeAdminConflict           Code = "LMS-ADM-006"
	CodeAdminUpdateFailed       Code = "LMS-ADM-007"
	CodeAdminDeleteFailed       Code = "LMS-ADM-008"
	CodeAdminInvalidRole        Code = "LMS-ADM-009"
	CodeAdminPinRequired        Code = "LMS-ADM-010"
	CodeAdminPasswordRequired   Code = "LMS-ADM-011"
	CodeAdminHashFailed         Code = "LMS-ADM-012"
	CodeAdminUsernameExists     Code = "LMS-ADM-013"
	CodeAdminPinStaffOnly       Code = "LMS-ADM-014"
	CodeAdminPasswordPupilOnly  Code = "LMS-ADM-015"
	CodeAdminClassroomNameReq   Code = "LMS-ADM-016"
	CodeAdminTeacherNotFound    Code = "LMS-ADM-017"
	CodeAdminClassroomExists    Code = "LMS-ADM-018"
	CodeAdminClassroomHasPupils Code = "LMS-ADM-019"
	CodeAdminCSVRequired        Code = "LMS-ADM-020"
	CodeAdminCSVInvalid         Code = "LMS-ADM-021"

	// Platform (SaaS)
	CodePlatformInvalidPayload  Code = "LMS-PLT-001"
	CodePlatformInvalidCreds    Code = "LMS-PLT-002"
	CodePlatformTokenFailed     Code = "LMS-PLT-003"
	CodePlatformQueryFailed     Code = "LMS-PLT-004"
	CodePlatformSchoolConflict  Code = "LMS-PLT-005"
	CodePlatformInvalidSchoolID Code = "LMS-PLT-006"
	CodePlatformInvalidRole     Code = "LMS-PLT-007"
	CodePlatformUsernameExists  Code = "LMS-PLT-008"

	// Interventions / SENCO
	CodeInterventionQueryFailed Code = "LMS-SNC-001"
	CodeInterventionGroupExists Code = "LMS-SNC-002"
	CodeInterventionUpdateFailed Code = "LMS-SNC-003"

	// Assessments / MTC
	CodeAssessmentQueryFailed  Code = "LMS-ASM-001"
	CodeAssessmentNotFound     Code = "LMS-ASM-002"
	CodeAssessmentStartFailed  Code = "LMS-ASM-003"
	CodeMTCSaveFailed          Code = "LMS-MTC-001"
	CodeMTCQueryFailed         Code = "LMS-MTC-002"
)

var messages = map[Code]string{
	CodeAuthMissingToken:    "missing token",
	CodeAuthInvalidToken:    "invalid token",
	CodeAuthForbidden:       "forbidden",
	CodeAuthRateLimited:     "rate limit exceeded",
	CodeAuthInvalidSchool:   "invalid school",
	CodeAuthInvalidCreds:    "invalid credentials",
	CodeAuthAccountLocked:   "account locked",
	CodeAuthRefreshInvalid:  "invalid refresh token",
	CodeAuthUnauthorized:    "unauthorized",
	CodeAuthInvalidPayload:  "invalid payload",
	CodeAuthPinRequired:     "school, username and 6-digit pin required",
	CodeAuthPasswordRequired: "school, username and password required",

	CodeSchoolsLoadFailed: "failed to load schools",

	CodeSessionInvalidPayload:    "invalid payload",
	CodeSessionQuestionNotFound:  "question not found",
	CodeSessionProcessFailed:     "failed to process answer",
	CodeSessionQueueFailed:       "failed to generate queue",
	CodeSessionQueryFailed:       "query failed",
	CodeSessionNotFound:          "not found",

	CodeTeacherQueryFailed:     "query failed",
	CodeTeacherPupilNotFound:   "pupil not found",
	CodeTeacherAssignInvalid:  "invalid payload",
	CodeTeacherAssignFailed:   "assign failed",
	CodeTeacherMarkingNotFound: "marking not found",
	CodeTeacherMarkingFailed:  "update failed",
	CodeTeacherHeadOnly:       "headteacher only",

	CodeAdminUnauthorized:       "unauthorized",
	CodeAdminInvalidID:          "invalid id",
	CodeAdminInvalidPayload:     "invalid payload",
	CodeAdminQueryFailed:        "query failed",
	CodeAdminNotFound:           "user not found",
	CodeAdminConflict:           "update failed",
	CodeAdminUpdateFailed:       "update failed",
	CodeAdminDeleteFailed:       "delete failed",
	CodeAdminInvalidRole:        "invalid role",
	CodeAdminPinRequired:        "pin required for pupils",
	CodeAdminPasswordRequired:   "password required for staff",
	CodeAdminHashFailed:         "hash failed",
	CodeAdminUsernameExists:     "username already exists",
	CodeAdminPinStaffOnly:       "pin only for pupils",
	CodeAdminPasswordPupilOnly:  "password not for pupils",
	CodeAdminClassroomNameReq:   "name required",
	CodeAdminTeacherNotFound:    "teacher not found",
	CodeAdminClassroomExists:    "classroom already exists",
	CodeAdminClassroomHasPupils: "classroom has pupils — reassign them first",
	CodeAdminCSVRequired:        "CSV file required (field: file)",
	CodeAdminCSVInvalid:         "invalid CSV",

	CodePlatformInvalidPayload:  "invalid payload",
	CodePlatformInvalidCreds:    "invalid credentials",
	CodePlatformTokenFailed:     "token error",
	CodePlatformQueryFailed:     "query failed",
	CodePlatformSchoolConflict:  "school slug or urn already exists",
	CodePlatformInvalidSchoolID: "invalid school id",
	CodePlatformInvalidRole:     "role must be it_admin or headteacher",
	CodePlatformUsernameExists:  "username already exists for this school",

	CodeInterventionQueryFailed:  "query failed",
	CodeInterventionGroupExists:  "group exists",
	CodeInterventionUpdateFailed: "update failed",

	CodeAssessmentQueryFailed: "query failed",
	CodeAssessmentNotFound:    "assessment not found",
	CodeAssessmentStartFailed: "failed to start assessment",
	CodeMTCSaveFailed:         "failed to save",
	CodeMTCQueryFailed:        "query failed",
}

// Message returns the public error text for a code.
func Message(code Code) string {
	if m, ok := messages[code]; ok {
		return m
	}
	return "unknown error"
}

// Write sends a JSON error body and logs the internal cause when provided.
func Write(c *gin.Context, status int, code Code, logErr error) {
	if logErr != nil {
		slog.Warn("api error", "code", code, "error", logErr.Error())
	}
	c.JSON(status, gin.H{
		"code":  string(code),
		"error": Message(code),
	})
}

// Abort stops the Gin chain with a coded JSON error (middleware).
func Abort(c *gin.Context, status int, code Code, logErr error) {
	if logErr != nil {
		slog.Warn("api error", "code", code, "error", logErr.Error())
	}
	c.AbortWithStatusJSON(status, gin.H{
		"code":  string(code),
		"error": Message(code),
	})
}
