package assessment

import "testing"

func TestAggregateFacts(t *testing.T) {
	ms := 1200
	results := []FactResult{
		{FactorA: 3, FactorB: 4, IsCorrect: true, ResponseTimeMs: &ms},
		{FactorA: 3, FactorB: 4, IsCorrect: false},
		{FactorA: 7, FactorB: 8, IsCorrect: true},
	}
	agg := AggregateFacts(results)
	if len(agg) != 2 {
		t.Fatalf("expected 2 fact keys, got %d", len(agg))
	}
	p34 := agg["3-4"]
	if p34.Attempts != 2 || p34.Correct != 1 {
		t.Fatalf("3x4 aggregate wrong: %+v", p34)
	}
	if p34.Accuracy != 50 {
		t.Fatalf("expected 50%% accuracy, got %v", p34.Accuracy)
	}
}

func TestAnalyzeMTC_WeakFacts(t *testing.T) {
	results := []FactResult{
		{FactorA: 6, FactorB: 7, IsCorrect: false},
		{FactorA: 6, FactorB: 7, IsCorrect: false},
		{FactorA: 2, FactorB: 2, IsCorrect: true},
		{FactorA: 2, FactorB: 2, IsCorrect: true},
	}
	a := AnalyzeMTC(results, 4)
	if len(a.WeakFacts) == 0 {
		t.Fatal("expected weak facts for 6x7")
	}
	if a.OverallAccuracy <= 0 {
		t.Fatalf("expected positive overall accuracy, got %v", a.OverallAccuracy)
	}
	if a.Summary == "" {
		t.Fatal("expected non-empty summary")
	}
}

func TestAnalyzeMTC_AllStrong(t *testing.T) {
	results := []FactResult{
		{FactorA: 2, FactorB: 5, IsCorrect: true},
		{FactorA: 3, FactorB: 4, IsCorrect: true},
	}
	a := AnalyzeMTC(results, 4)
	if len(a.WeakFacts) != 0 {
		t.Fatalf("expected no weak facts, got %d", len(a.WeakFacts))
	}
}
