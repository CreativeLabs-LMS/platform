package adaptive

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"

	"github.com/google/uuid"
)

type MTCConfig struct {
	QuestionCount    int
	TimeLimitSeconds int
	Tables           []int
	Label            string
}

func MTCConfigForYear(yearGroup int) MTCConfig {
	if yearGroup >= 4 {
		return MTCConfig{
			QuestionCount:    25,
			TimeLimitSeconds: 6,
			Tables:           []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
			Label:            "MTC Check Practice",
		}
	}
	return MTCConfig{
		QuestionCount:    20,
		TimeLimitSeconds: 6,
		Tables:           []int{2, 3, 4, 5, 8, 10},
		Label:            "Times Tables Practice",
	}
}

func (s *Service) GenerateMTCQueue(ctx context.Context, pupilID uuid.UUID, yearGroup int) (uuid.UUID, []uuid.UUID, MTCConfig, error) {
	cfg := MTCConfigForYear(yearGroup)
	sessionID := uuid.New()

	var moduleID uuid.UUID
	err := s.db.QueryRow(ctx, `
		SELECT id FROM curriculum_modules WHERE sub_skill_key = 'arithmetic.times_tables' LIMIT 1
	`).Scan(&moduleID)
	if err != nil {
		return sessionID, nil, cfg, fmt.Errorf("times tables module not found: %w", err)
	}

	type pair struct{ a, b int }
	allowed := make(map[pair]bool)
	for _, a := range cfg.Tables {
		for _, b := range cfg.Tables {
			allowed[pair{a, b}] = true
		}
	}

	pairs := make([]pair, 0, len(allowed))
	for p := range allowed {
		pairs = append(pairs, p)
	}
	rand.Shuffle(len(pairs), func(i, j int) { pairs[i], pairs[j] = pairs[j], pairs[i] })

	if len(pairs) > cfg.QuestionCount {
		pairs = pairs[:cfg.QuestionCount]
	}

	ids := make([]uuid.UUID, len(pairs))
	for i, p := range pairs {
		qid := uuid.New()
		ids[i] = qid
		answer := p.a * p.b
		qData, _ := json.Marshal(map[string]interface{}{
			"ui_component": "TimesTables",
			"prompt":       fmt.Sprintf("What is %d × %d?", p.a, p.b),
			"config": map[string]interface{}{
				"table":       p.a,
				"multiplier":  p.b,
				"timeLimit":   cfg.TimeLimitSeconds,
				"mtcMode":     true,
				"autoAdvance": true,
			},
		})
		correct, _ := json.Marshal(map[string]int{"answer": answer})

		_, err := s.db.Exec(ctx, `
			INSERT INTO interactive_questions (id, module_id, difficulty_rating, question_data, correct_answer_payload, scaffolding_hints)
			VALUES ($1, $2, 2, $3, $4, '[]')
		`, qid, moduleID, qData, correct)
		if err != nil {
			return sessionID, nil, cfg, err
		}
	}

	_, _, err = s.persistQueue(ctx, pupilID, sessionID, ids)
	return sessionID, ids, cfg, err
}