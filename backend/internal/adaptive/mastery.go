package adaptive

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const masteryThreshold = 0.8

func (s *Service) EffectiveYearGroup(ctx context.Context, pupilID uuid.UUID, enrolledYear int) int {
	if enrolledYear <= 1 {
		return 1
	}
	prevYear := enrolledYear - 1
	var total, mastered int
	err := s.db.QueryRow(ctx, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE COALESCE(psr.ems, 0) >= $3)
		FROM curriculum_modules cm
		LEFT JOIN pupil_skill_ratings psr ON psr.pupil_id = $1 AND psr.sub_skill_key = cm.sub_skill_key
		WHERE cm.year_group = $2
	`, pupilID, prevYear, masteryThreshold).Scan(&total, &mastered)
	if err != nil || total == 0 {
		return enrolledYear
	}
	if float64(mastered)/float64(total) >= masteryThreshold {
		return enrolledYear
	}
	if prevYear < 1 {
		return 1
	}
	return prevYear
}

func (s *Service) DifficultyOffset(ctx context.Context, pupilID uuid.UUID, subSkillKey string) int {
	key := fmt.Sprintf("pupil:%s:difficulty_offset:%s", pupilID.String(), subSkillKey)
	val, err := s.redis.Get(ctx, key).Int()
	if err != nil {
		return 0
	}
	return val
}

func (s *Service) StepBackDifficulty(ctx context.Context, pupilID uuid.UUID, subSkillKey string) {
	key := fmt.Sprintf("pupil:%s:difficulty_offset:%s", pupilID.String(), subSkillKey)
	cur, _ := s.redis.Get(ctx, key).Int()
	s.redis.Set(ctx, key, cur+1, 0)
}

func (s *Service) PreferredUIComponent(ctx context.Context, pupilID uuid.UUID, subSkillKey string) string {
	key := fmt.Sprintf("pupil:%s:cpa_prefer:%s", pupilID.String(), subSkillKey)
	val, err := s.redis.Get(ctx, key).Result()
	if err != nil {
		return ""
	}
	return val
}

func (s *Service) SetCPAPreference(ctx context.Context, pupilID uuid.UUID, subSkillKey, uiComponent string) {
	key := fmt.Sprintf("pupil:%s:cpa_prefer:%s", pupilID.String(), subSkillKey)
	s.redis.Set(ctx, key, uiComponent, 7*24*time.Hour)
}
