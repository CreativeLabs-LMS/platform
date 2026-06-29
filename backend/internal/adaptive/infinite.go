package adaptive

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	rediskeys "github.com/maths-lms/backend/internal/redis"
)

const (
	initialQueueSize  = 15
	refillBatchSize   = 10
	refillThreshold   = 4
	recentHistorySize = 300
	recentHistoryTTL  = 7 * 24 * time.Hour
)

func recentKey(pupilID string) string {
	return fmt.Sprintf("pupil:%s:recent_sigs", pupilID)
}

func (s *Service) loadRecentSignatures(ctx context.Context, pupilID uuid.UUID) (map[string]bool, error) {
	vals, err := s.redis.LRange(ctx, recentKey(pupilID.String()), 0, recentHistorySize-1).Result()
	if err != nil {
		return map[string]bool{}, err
	}
	m := make(map[string]bool, len(vals))
	for _, v := range vals {
		m[v] = true
	}
	return m, nil
}

func (s *Service) markSignature(ctx context.Context, pupilID uuid.UUID, signature string) {
	if signature == "" {
		return
	}
	key := recentKey(pupilID.String())
	pipe := s.redis.Pipeline()
	pipe.LRem(ctx, key, 0, signature)
	pipe.LPush(ctx, key, signature)
	pipe.LTrim(ctx, key, 0, recentHistorySize-1)
	pipe.Expire(ctx, key, recentHistoryTTL)
	_, _ = pipe.Exec(ctx)
}

func (s *Service) generateFreshQuestions(ctx context.Context, pupilID uuid.UUID, yearGroup int, opts *QueueOptions, count int) ([]uuid.UUID, error) {
	strand := ""
	subSkillKey := ""
	if opts != nil {
		strand = opts.Strand
		subSkillKey = opts.SubSkillKey
	}
	modules, err := s.gen.LoadModules(ctx, yearGroup, strand, subSkillKey)
	if err != nil {
		return nil, err
	}
	recent, _ := s.loadRecentSignatures(ctx, pupilID)
	generated, err := s.gen.GenerateBatch(ctx, modules, count, recent, yearGroup)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(generated))
	for i, g := range generated {
		ids[i] = g.ID
		s.markSignature(ctx, pupilID, g.Signature)
	}
	return ids, nil
}

func (s *Service) RefillQueueIfNeeded(ctx context.Context, pupilID uuid.UUID, yearGroup int, opts *QueueOptions) error {
	if opts != nil && opts.Mode == "mtc" {
		return nil
	}
	length, err := s.GetQueueLength(ctx, pupilID)
	if err != nil || length >= refillThreshold {
		return err
	}
	ids, err := s.generateFreshQuestions(ctx, pupilID, yearGroup, opts, refillBatchSize)
	if err != nil || len(ids) == 0 {
		return err
	}
	queueKey := rediskeys.QueueKey(pupilID.String())
	pipe := s.redis.Pipeline()
	for _, id := range ids {
		pipe.RPush(ctx, queueKey, id.String())
	}
	_, err = pipe.Exec(ctx)
	if err == nil {
		_, _ = s.db.Exec(ctx, `
			UPDATE practice_sessions SET questions_total = questions_total + $1
			WHERE id = (SELECT id FROM practice_sessions WHERE pupil_id = $2 AND completed_at IS NULL ORDER BY started_at DESC LIMIT 1)
		`, len(ids), pupilID)
	}
	return err
}

func (s *Service) GetQueueOptions(ctx context.Context, pupilID uuid.UUID) *QueueOptions {
	val, err := s.redis.Get(ctx, rediskeys.SessionKey(pupilID.String())+"_opts").Result()
	if err != nil {
		return nil
	}
	var opts QueueOptions
	if json.Unmarshal([]byte(val), &opts) == nil {
		return &opts
	}
	return nil
}

func (s *Service) SaveQueueOptions(ctx context.Context, pupilID uuid.UUID, opts *QueueOptions) {
	if opts == nil {
		return
	}
	data, _ := json.Marshal(opts)
	s.redis.Set(ctx, rediskeys.SessionKey(pupilID.String())+"_opts", data, 24*time.Hour)
}
