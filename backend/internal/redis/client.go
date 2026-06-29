package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func Connect(ctx context.Context, redisURL string) (*redis.Client, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	client := redis.NewClient(opts)
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return client, nil
}

const AnswerEventsStream = "answer_events"

func QueueKey(pupilID string) string {
	return fmt.Sprintf("pupil:%s:queue", pupilID)
}

func SessionKey(pupilID string) string {
	return fmt.Sprintf("pupil:%s:session", pupilID)
}

func MTCSessionKey(sessionID string) string {
	return fmt.Sprintf("mtc:session:%s", sessionID)
}
