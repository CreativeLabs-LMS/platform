package generator

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/maths-lms/backend/internal/validation"
)

func TestClampDifficulty_Bounds(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 100; i++ {
		d := clampDifficulty(3, 5, rng)
		if d < 1 || d > 5 {
			t.Fatalf("difficulty out of bounds: %d", d)
		}
	}
}

func TestSig_DedupKey(t *testing.T) {
	a := sig("module", 1, "prompt")
	b := sig("module", 1, "prompt")
	c := sig("module", 2, "prompt")
	if a != b {
		t.Fatal("sig should be deterministic")
	}
	if a == c {
		t.Fatal("sig should differ for different inputs")
	}
}

func TestGeneratedTimesTables_ValidatesCorrect(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	m := Module{UIComponent: "TimesTables", SubSkillKey: "arithmetic.times_tables", YearGroup: 4}
	g := generateForModule(m, 3, rng)
	if g == nil {
		t.Fatal("nil generated question")
	}
	result := validation.ValidateAnswer("TimesTables", g.CorrectAnswerPayload, g.CorrectAnswerPayload, 0)
	if !result.IsCorrect {
		t.Fatalf("generated answer should self-validate: %s", result.Message)
	}
}

func TestGeneratedNumberBonds_ValidatesCorrect(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	m := Module{UIComponent: "NumberBonds", SubSkillKey: "place_value.number_bonds_10", YearGroup: 1}
	g := generateForModule(m, 2, rng)
	if g == nil {
		t.Fatal("nil generated question")
	}
	var payload map[string]interface{}
	if err := json.Unmarshal(g.QuestionData, &payload); err != nil {
		t.Fatal(err)
	}
	result := validation.ValidateAnswer("NumberBonds", g.CorrectAnswerPayload, g.CorrectAnswerPayload, 0)
	if !result.IsCorrect {
		t.Fatalf("generated answer should self-validate: %s", result.Message)
	}
}
