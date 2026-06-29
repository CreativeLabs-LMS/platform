package adaptive

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/maths-lms/backend/internal/generator"
	rediskeys "github.com/maths-lms/backend/internal/redis"
)

type Service struct {
	db    *pgxpool.Pool
	redis *redis.Client
	gen   *generator.Service
}

func NewService(db *pgxpool.Pool, redis *redis.Client) *Service {
	return &Service{db: db, redis: redis, gen: generator.New(db)}
}

func UpdateEMS(current float64, isCorrect bool, responseTimeSec float64, difficulty int, hintsUsed int, partialCredit float64) (float64, float64) {
	if isCorrect || partialCredit >= 0.5 {
		speedBonus := 0.0
		if responseTimeSec < 5.0 {
			speedBonus = 0.05
		}
		delta := (0.1 * float64(difficulty) / 5.0) + speedBonus
		if partialCredit < 1.0 {
			delta *= partialCredit
		}
		newEMS := math.Min(current+delta, 1.0)
		return newEMS, delta
	}
	penalty := 0.15 + (float64(hintsUsed) * 0.05)
	newEMS := math.Max(current-penalty, 0.0)
	return newEMS, -penalty
}

func ReviewIntervalHours(ems float64) int {
	switch {
	case ems < 0.3:
		return 4
	case ems < 0.6:
		return 24
	case ems < 0.8:
		return 72
	case ems < 0.95:
		return 168
	default:
		return 720
	}
}

type skillRow struct {
	SubSkillKey string
	EMS         float64
}

type QueueOptions struct {
	Strand      string
	SubSkillKey string
	Mode        string
}

func (s *Service) ClearQueue(ctx context.Context, pupilID uuid.UUID) error {
	queueKey := rediskeys.QueueKey(pupilID.String())
	sessionKey := rediskeys.SessionKey(pupilID.String())
	return s.redis.Del(ctx, queueKey, sessionKey, sessionKey+"_opts").Err()
}

func (s *Service) GenerateQueue(ctx context.Context, pupilID uuid.UUID, yearGroup int, opts *QueueOptions) (uuid.UUID, []uuid.UUID, error) {
	s.SaveQueueOptions(ctx, pupilID, opts)
	if opts != nil && opts.Mode == "mtc" {
		sessionID, ids, _, err := s.GenerateMTCQueue(ctx, pupilID, yearGroup)
		return sessionID, ids, err
	}

	sessionID := uuid.New()
	effectiveYear := s.EffectiveYearGroup(ctx, pupilID, yearGroup)

	selected, err := s.composeAdaptiveQueue(ctx, pupilID, effectiveYear, opts, initialQueueSize)
	if err != nil || len(selected) == 0 {
		seen := make(map[uuid.UUID]bool)
		selected, err = s.pickQuestions(ctx, pupilID, effectiveYear, func(float64) bool { return true }, initialQueueSize, seen, false)
		if err != nil {
			return sessionID, nil, err
		}
	}

	return s.persistQueue(ctx, pupilID, sessionID, selected)
}

func (s *Service) composeAdaptiveQueue(ctx context.Context, pupilID uuid.UUID, yearGroup int, opts *QueueOptions, count int) ([]uuid.UUID, error) {
	if opts != nil && (opts.Strand != "" || opts.SubSkillKey != "" || opts.Mode == "mtc") {
		return s.generateFreshQuestions(ctx, pupilID, yearGroup, opts, count)
	}
	seen := make(map[uuid.UUID]bool)
	var selected []uuid.UUID
	appendPick := func(ids []uuid.UUID) {
		for _, id := range ids {
			if !seen[id] {
				selected = append(selected, id)
				seen[id] = true
			}
		}
	}
	low, _ := s.pickQuestions(ctx, pupilID, yearGroup, func(e float64) bool { return e < 0.5 }, count*4/10, seen, false)
	appendPick(low)
	mid, _ := s.pickQuestions(ctx, pupilID, yearGroup, func(e float64) bool { return e >= 0.5 && e < 0.8 }, count*3/10, seen, false)
	appendPick(mid)
	high, _ := s.pickQuestions(ctx, pupilID, yearGroup, func(e float64) bool { return e >= 0.8 }, count*2/10, seen, false)
	appendPick(high)
	stretch, _ := s.pickQuestions(ctx, pupilID, yearGroup, func(e float64) bool { return true }, count/10, seen, true)
	appendPick(stretch)
	if len(selected) < count {
		fresh, err := s.generateFreshQuestions(ctx, pupilID, yearGroup, opts, count-len(selected))
		if err != nil {
			return selected, err
		}
		for _, id := range fresh {
			if !seen[id] {
				selected = append(selected, id)
				seen[id] = true
			}
		}
	}
	if len(selected) > count {
		selected = selected[:count]
	}
	return selected, nil
}

func (s *Service) AssignFixedQueue(ctx context.Context, pupilID uuid.UUID, questionIDs []uuid.UUID) (uuid.UUID, error) {
	_ = s.ClearQueue(ctx, pupilID)
	sessionID := uuid.New()
	_, _, err := s.persistQueue(ctx, pupilID, sessionID, questionIDs)
	return sessionID, err
}

func (s *Service) persistQueue(ctx context.Context, pupilID uuid.UUID, sessionID uuid.UUID, selected []uuid.UUID) (uuid.UUID, []uuid.UUID, error) {
	_, err := s.db.Exec(ctx, `
		INSERT INTO practice_sessions (id, pupil_id, questions_total) VALUES ($1, $2, $3)
	`, sessionID, pupilID, len(selected))
	if err != nil {
		return sessionID, nil, err
	}

	queueKey := rediskeys.QueueKey(pupilID.String())
	pipe := s.redis.Pipeline()
	pipe.Del(ctx, queueKey)
	for _, qid := range selected {
		pipe.RPush(ctx, queueKey, qid.String())
	}
	sessionData, _ := json.Marshal(map[string]string{"session_id": sessionID.String()})
	pipe.Set(ctx, rediskeys.SessionKey(pupilID.String()), sessionData, 24*time.Hour)
	_, err = pipe.Exec(ctx)

	return sessionID, selected, err
}

func (s *Service) pickTopicQuestions(ctx context.Context, pupilID uuid.UUID, yearGroup int, opts *QueueOptions, limit int) ([]uuid.UUID, error) {
	query := `
		SELECT iq.id
		FROM interactive_questions iq
		JOIN curriculum_modules cm ON cm.id = iq.module_id
		WHERE cm.year_group <= $1`
	args := []interface{}{yearGroup + 1}
	argN := 2
	if opts.Strand != "" {
		query += fmt.Sprintf(" AND cm.strand = $%d", argN)
		args = append(args, opts.Strand)
		argN++
	}
	if opts.SubSkillKey != "" {
		query += fmt.Sprintf(" AND cm.sub_skill_key = $%d", argN)
		args = append(args, opts.SubSkillKey)
		argN++
	}
	query += fmt.Sprintf(" ORDER BY RANDOM() LIMIT $%d", argN)
	args = append(args, limit)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (s *Service) pickQuestions(ctx context.Context, pupilID uuid.UUID, yearGroup int, filter func(float64) bool, limit int, seen map[uuid.UUID]bool, stretch bool) ([]uuid.UUID, error) {
	difficultyClause := ""
	if stretch {
		difficultyClause = "AND iq.difficulty_rating >= LEAST(cm.year_group, 5)"
	}

	rows, err := s.db.Query(ctx, fmt.Sprintf(`
		SELECT iq.id, cm.sub_skill_key,
		       COALESCE(psr.ems, 0)::float8 as ems,
		       iq.difficulty_rating
		FROM interactive_questions iq
		JOIN curriculum_modules cm ON cm.id = iq.module_id
		LEFT JOIN pupil_skill_ratings psr ON psr.pupil_id = $1 AND psr.sub_skill_key = cm.sub_skill_key
		WHERE cm.year_group <= $2 %s
		ORDER BY RANDOM()
		LIMIT 50
	`, difficultyClause), pupilID, yearGroup+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type candidate struct {
		id       uuid.UUID
		ems      float64
		difficulty int
	}
	var candidates []candidate
	for rows.Next() {
		var c candidate
		var subSkill string
		if err := rows.Scan(&c.id, &subSkill, &c.ems, &c.difficulty); err != nil {
			return nil, err
		}
		if filter(c.ems) && !seen[c.id] {
			candidates = append(candidates, c)
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].ems < candidates[j].ems
	})

	result := make([]uuid.UUID, 0, limit)
	for _, c := range candidates {
		if len(result) >= limit {
			break
		}
		result = append(result, c.id)
		seen[c.id] = true
	}
	return result, nil
}

func (s *Service) ProcessAnswerEvent(ctx context.Context, pupilID, questionID, sessionID uuid.UUID, isCorrect bool, partialCredit float64, responseTimeMs, hintsUsed int) (float64, float64, error) {
	var subSkillKey string
	var difficulty int
	var currentEMS float64

	err := s.db.QueryRow(ctx, `
		SELECT cm.sub_skill_key, iq.difficulty_rating,
		       COALESCE(psr.ems, 0)::float8
		FROM interactive_questions iq
		JOIN curriculum_modules cm ON cm.id = iq.module_id
		LEFT JOIN pupil_skill_ratings psr ON psr.pupil_id = $1 AND psr.sub_skill_key = cm.sub_skill_key
		WHERE iq.id = $2
	`, pupilID, questionID).Scan(&subSkillKey, &difficulty, &currentEMS)
	if err != nil {
		return 0, 0, err
	}

	responseTimeSec := float64(responseTimeMs) / 1000.0
	newEMS, delta := UpdateEMS(currentEMS, isCorrect, responseTimeSec, difficulty, hintsUsed, partialCredit)
	intervalHours := ReviewIntervalHours(newEMS)
	nextReview := time.Now().Add(time.Duration(intervalHours) * time.Hour)

	streak := 0
	if isCorrect {
		var prevStreak int
		_ = s.db.QueryRow(ctx, `
			SELECT COALESCE(correct_streak, 0) FROM pupil_skill_ratings
			WHERE pupil_id = $1 AND sub_skill_key = $2
		`, pupilID, subSkillKey).Scan(&prevStreak)
		streak = prevStreak + 1
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO pupil_skill_ratings (pupil_id, sub_skill_key, ems, next_review_at, total_attempts, correct_streak, last_updated)
		VALUES ($1, $2, $3, $4, 1, $5, NOW())
		ON CONFLICT (pupil_id, sub_skill_key) DO UPDATE SET
			ems = $3,
			next_review_at = $4,
			total_attempts = pupil_skill_ratings.total_attempts + 1,
			correct_streak = CASE WHEN $6 THEN pupil_skill_ratings.correct_streak + 1 ELSE 0 END,
			last_updated = NOW()
	`, pupilID, subSkillKey, newEMS, nextReview, streak, isCorrect)
	if err != nil {
		return 0, 0, err
	}

	if newEMS >= 0.8 && currentEMS < 0.8 {
		_, _ = s.db.Exec(ctx, `
			INSERT INTO pupil_badges (pupil_id, sub_skill_key) VALUES ($1, $2)
			ON CONFLICT DO NOTHING
		`, pupilID, subSkillKey)
	}

	go s.checkPersistentStruggle(context.Background(), pupilID, subSkillKey)

	eventPayload, _ := json.Marshal(map[string]interface{}{
		"pupil_id":    pupilID.String(),
		"question_id": questionID.String(),
		"session_id":  sessionID.String(),
		"is_correct":  isCorrect,
		"ems":         newEMS,
	})
	_ = s.redis.XAdd(ctx, &redis.XAddArgs{
		Stream: rediskeys.AnswerEventsStream,
		Values: map[string]interface{}{"data": string(eventPayload)},
	}).Err()

	return newEMS, delta, nil
}

func (s *Service) checkPersistentStruggle(ctx context.Context, pupilID uuid.UUID, subSkillKey string) {
	rows, err := s.db.Query(ctx, `
		SELECT ae.is_correct
		FROM answer_events ae
		JOIN interactive_questions iq ON iq.id = ae.question_id
		JOIN curriculum_modules cm ON cm.id = iq.module_id
		WHERE ae.pupil_id = $1 AND cm.sub_skill_key = $2
		ORDER BY ae.answered_at DESC
		LIMIT 30
	`, pupilID, subSkillKey)
	if err != nil {
		return
	}
	defer rows.Close()

	var results []bool
	for rows.Next() {
		var correct bool
		if rows.Scan(&correct) == nil {
			results = append(results, correct)
		}
	}
	if len(results) < 10 {
		return
	}

	sessionSize := 10
	lowSessions := 0
	for i := 0; i+sessionSize <= len(results); i += sessionSize {
		correct := 0
		for j := i; j < i+sessionSize; j++ {
			if results[j] {
				correct++
			}
		}
		if float64(correct)/float64(sessionSize) < 0.5 {
			lowSessions++
		} else {
			break
		}
	}

	if lowSessions >= 3 {
		var displayName string
		_ = s.db.QueryRow(ctx, `SELECT display_name FROM users WHERE id = $1`, pupilID).Scan(&displayName)
		msg := fmt.Sprintf("%s has attempted %s 3 times this week with consistent difficulty. Consider a targeted intervention session.", displayName, subSkillKey)
		_, _ = s.db.Exec(ctx, `
			INSERT INTO teacher_alerts (pupil_id, sub_skill_key, message)
			SELECT $1, $2, $3 WHERE NOT EXISTS (
				SELECT 1 FROM teacher_alerts
				WHERE pupil_id = $1 AND sub_skill_key = $2 AND acknowledged = FALSE
				AND created_at > NOW() - INTERVAL '7 days'
			)
		`, pupilID, subSkillKey, msg)
		_, _ = s.db.Exec(ctx, `
			UPDATE pupil_skill_ratings SET consecutive_low_sessions = consecutive_low_sessions + 1
			WHERE pupil_id = $1 AND sub_skill_key = $2
		`, pupilID, subSkillKey)
		s.StepBackDifficulty(ctx, pupilID, subSkillKey)
		if strings.HasPrefix(subSkillKey, "arithmetic.column") || strings.HasPrefix(subSkillKey, "arithmetic.long") {
			s.SetCPAPreference(ctx, pupilID, subSkillKey, "Base10Blocks")
		}
	}
}

func (s *Service) PopNextQuestion(ctx context.Context, pupilID uuid.UUID) error {
	_, err := s.redis.LPop(ctx, rediskeys.QueueKey(pupilID.String())).Result()
	if err == redis.Nil {
		return nil
	}
	return err
}

func (s *Service) PeekNextQuestion(ctx context.Context, pupilID uuid.UUID) (*uuid.UUID, error) {
	val, err := s.redis.LIndex(ctx, rediskeys.QueueKey(pupilID.String()), 0).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(val)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (s *Service) GetQueueLength(ctx context.Context, pupilID uuid.UUID) (int64, error) {
	return s.redis.LLen(ctx, rediskeys.QueueKey(pupilID.String())).Result()
}

func (s *Service) PeekQueue(ctx context.Context, pupilID uuid.UUID) ([]uuid.UUID, error) {
	vals, err := s.redis.LRange(ctx, rediskeys.QueueKey(pupilID.String()), 0, -1).Result()
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(vals))
	for _, v := range vals {
		if id, err := uuid.Parse(v); err == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (s *Service) GetSessionID(ctx context.Context, pupilID uuid.UUID) (*uuid.UUID, error) {
	val, err := s.redis.Get(ctx, rediskeys.SessionKey(pupilID.String())).Result()
	if err != nil {
		return nil, err
	}
	var data map[string]string
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return nil, err
	}
	id, err := uuid.Parse(data["session_id"])
	if err != nil {
		return nil, err
	}
	return &id, nil
}
