package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/maths-lms/backend/internal/config"
	"github.com/maths-lms/backend/internal/database"
	redispkg "github.com/maths-lms/backend/internal/redis"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	rdb, err := redispkg.Connect(ctx, cfg.RedisURL)
	if err != nil {
		slog.Error("redis connection failed", "error", err)
		os.Exit(1)
	}
	defer rdb.Close()

	stream := redispkg.AnswerEventsStream
	group := "adaptive_workers"
	_ = rdb.XGroupCreateMkStream(ctx, stream, group, "0").Err()

	slog.Info("worker started", "stream", stream)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for {
			streams, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    group,
				Consumer: "worker-1",
				Streams:  []string{stream, ">"},
				Count:    10,
				Block:    2 * time.Second,
			}).Result()
			if err != nil {
				continue
			}
			for _, s := range streams {
				for _, msg := range s.Messages {
					slog.Info("processed answer event", "id", msg.ID)
					rdb.XAck(ctx, stream, group, msg.ID)
				}
			}
		}
	}()

	<-stop
	slog.Info("worker stopped")
}
