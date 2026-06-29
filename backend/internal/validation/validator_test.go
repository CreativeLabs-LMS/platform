package validation

import (
	"encoding/json"
	"testing"
)

func TestParseFraction(t *testing.T) {
	cases := map[string]float64{
		"2/4": 0.5, "4/8": 0.5, "10/20": 0.5, "1/2": 0.5,
		"3/4": 0.75, "bad": -1, "1/0": -1,
	}
	for input, want := range cases {
		got := parseFraction(input)
		if got != want {
			t.Errorf("parseFraction(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestValidateTypedFractions(t *testing.T) {
	payload, _ := json.Marshal(map[string]interface{}{
		"typed": []string{"2/4", "4/8", "10/20"},
	})
	correct, _ := json.Marshal(map[string]interface{}{"target": 0.5})
	result := validateFractionWall(payload, correct)
	if !result.IsCorrect {
		t.Fatalf("expected correct, got %q", result.Message)
	}
}

func TestValidateAnswer_UnknownComponent(t *testing.T) {
	result := ValidateAnswer("NotARealModule", json.RawMessage(`{}`), json.RawMessage(`{}`), 0)
	if result.IsCorrect {
		t.Fatal("unknown component should not be correct")
	}
	if result.FeedbackType != "error" {
		t.Fatalf("expected error feedback, got %q", result.FeedbackType)
	}
}

func TestValidateTimesTables(t *testing.T) {
	pupil, _ := json.Marshal(map[string]int{"answer": 42})
	correct, _ := json.Marshal(map[string]int{"answer": 42})
	result := ValidateAnswer("TimesTables", pupil, correct, 0)
	if !result.IsCorrect {
		t.Fatalf("expected correct: %s", result.Message)
	}
}

func TestValidateNumberBonds(t *testing.T) {
	pupil, _ := json.Marshal(map[string]int{"answer": 10})
	correct, _ := json.Marshal(map[string]int{"answer": 10})
	result := ValidateAnswer("NumberBonds", pupil, correct, 0)
	if !result.IsCorrect {
		t.Fatalf("expected correct: %s", result.Message)
	}
}

func TestValidateExplainMistake_KeywordMatch(t *testing.T) {
	pupil, _ := json.Marshal(map[string]string{"explanation": "They forgot to carry the one in the tens column"})
	correct, _ := json.Marshal(map[string]interface{}{
		"keywords": []string{"carry", "tens"},
	})
	result := ValidateAnswer("ExplainMistake", pupil, correct, 0)
	if !result.IsCorrect && result.PartialCredit < 0.5 {
		t.Fatalf("expected match or partial credit, got %+v", result)
	}
}

func TestValidateColumnMethod_WrongAnswer(t *testing.T) {
	pupil, _ := json.Marshal(map[string]interface{}{"answer": []int{1, 2, 3}, "carry": []int{}})
	correct, _ := json.Marshal(map[string]interface{}{"answer": []int{5, 3, 5}, "carry": []int{}})
	result := ValidateAnswer("ColumnMethod", pupil, correct, 0)
	if result.IsCorrect {
		t.Fatal("wrong column answer should fail")
	}
}
