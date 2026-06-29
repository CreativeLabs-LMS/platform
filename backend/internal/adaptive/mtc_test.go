package adaptive

import "testing"

func TestMTCConfigForYear_Year4Plus(t *testing.T) {
	cfg := MTCConfigForYear(4)
	if cfg.QuestionCount != 25 {
		t.Fatalf("expected 25 questions, got %d", cfg.QuestionCount)
	}
	if cfg.TimeLimitSeconds != 6 {
		t.Fatalf("expected 6s limit, got %d", cfg.TimeLimitSeconds)
	}
	if len(cfg.Tables) < 10 {
		t.Fatalf("expected full tables set for Y4+, got %v", cfg.Tables)
	}
}

func TestMTCConfigForYear_BelowYear4(t *testing.T) {
	cfg := MTCConfigForYear(3)
	if cfg.QuestionCount != 20 {
		t.Fatalf("expected 20 questions, got %d", cfg.QuestionCount)
	}
	if len(cfg.Tables) != 6 {
		t.Fatalf("expected 6 tables for Y3, got %v", cfg.Tables)
	}
}
