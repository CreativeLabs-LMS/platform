package validation

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Result struct {
	IsCorrect     bool
	PartialCredit float64
	Message       string
	FeedbackType  string
}

func ValidateAnswer(uiComponent string, pupilAnswer, correctPayload json.RawMessage, hintsUsed int) Result {
	switch uiComponent {
	case "Base10Blocks":
		return validateBase10(pupilAnswer, correctPayload, hintsUsed)
	case "FractionWall":
		return validateFractionWall(pupilAnswer, correctPayload)
	case "NumberLineEstimator":
		return validateNumberLine(pupilAnswer, correctPayload)
	case "ColumnMethod":
		return validateColumnMethod(pupilAnswer, correctPayload)
	case "LongMultiplication":
		return validateLongMultiplication(pupilAnswer, correctPayload)
	case "BODMASSequencer":
		return validateBODMAS(pupilAnswer, correctPayload)
	case "TimesTables":
		return validateTimesTables(pupilAnswer, correctPayload)
	case "AnalogClock":
		return validateAnalogClock(pupilAnswer, correctPayload)
	case "ShapeMatrix":
		return validateShapeMatrix(pupilAnswer, correctPayload)
	case "PerimeterAreaGrid":
		return validatePerimeterArea(pupilAnswer, correctPayload)
	case "LiveGraphBuilder":
		return validateLiveGraph(pupilAnswer, correctPayload)
	case "PictogramBuilder":
		return validatePictogram(pupilAnswer, correctPayload)
	case "FractionVisualizer":
		return validateFractionVisualizer(pupilAnswer, correctPayload)
	case "NumberBonds":
		return validateNumberBonds(pupilAnswer, correctPayload)
	case "LongDivision":
		return validateLongDivision(pupilAnswer, correctPayload)
	case "ExplainMistake":
		return validateExplainMistake(pupilAnswer, correctPayload)
	case "RatioModule":
		return validateRatioModule(pupilAnswer, correctPayload)
	default:
		return Result{IsCorrect: false, Message: "Unknown question type", FeedbackType: "error"}
	}
}

func validateBase10(a, c json.RawMessage, hintsUsed int) Result {
	var pupil, correct map[string]interface{}
	if err := json.Unmarshal(a, &pupil); err != nil {
		return Result{IsCorrect: false, Message: "Invalid answer format", FeedbackType: "error"}
	}
	if err := json.Unmarshal(c, &correct); err != nil {
		return Result{IsCorrect: false, Message: "Validation error", FeedbackType: "error"}
	}

	cols := []string{"thousands", "hundreds", "tens", "ones", "tenths", "hundredths"}
	allMatch := true
	for _, col := range cols {
		if cv, ok := correct[col]; ok {
			pv := toFloat(pupil[col])
			if int(pv) != int(toFloat(cv)) {
				allMatch = false
			}
		}
	}

	target := int(toFloat(correct["target"]))
	if allMatch {
		return Result{
			IsCorrect: true, PartialCredit: 1.0,
			Message: fmt.Sprintf("Excellent! You correctly built %d.", target),
			FeedbackType: "success",
		}
	}

	if hintsUsed == 0 {
		return Result{
			IsCorrect: false, PartialCredit: 0,
			Message: fmt.Sprintf("How many hundreds are in %d? Look at the first digit.", target),
			FeedbackType: "scaffold",
		}
	}
	return Result{
		IsCorrect: false, PartialCredit: 0,
		Message: "Check each column carefully — hundreds, tens, and ones.",
		FeedbackType: "hint",
	}
}

func validateFractionWall(a, c json.RawMessage) Result {
	var pupil struct {
		Selected []float64 `json:"selected"`
		Typed    []string  `json:"typed,omitempty"`
	}
	var correct struct {
		Target         float64   `json:"target"`
		ValidSegments  []float64 `json:"valid_segments"`
		RequireMultiRow bool     `json:"require_multi_row"`
		Rows           []int     `json:"selected_rows,omitempty"`
	}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)

	if len(pupil.Typed) > 0 {
		return validateTypedFractions(pupil.Typed, correct.Target)
	}

	sum := 0.0
	for _, v := range pupil.Selected {
		sum += v
	}
	if math.Abs(sum-correct.Target) > 0.001 {
		return Result{
			IsCorrect: false,
			Message:   fmt.Sprintf("Your selection adds up to %.2f, not %.2f.", sum, correct.Target),
			FeedbackType: "hint",
		}
	}
	if correct.RequireMultiRow {
		var pupilRows struct {
			Rows []int `json:"rows"`
		}
		json.Unmarshal(a, &pupilRows)
		if len(pupilRows.Rows) < 2 {
			return Result{
				IsCorrect: false,
				Message:   "Use tiles from at least two different rows to show equivalence.",
				FeedbackType: "hint",
			}
		}
	}
	return Result{
		IsCorrect: true, PartialCredit: 1.0,
		Message: "Well done! You found equivalent fractions.",
		FeedbackType: "success",
	}
}

func validateTypedFractions(typed []string, target float64) Result {
	validCount := 0
	seen := make(map[string]bool)
	for _, t := range typed {
		t = strings.TrimSpace(t)
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		if math.Abs(parseFraction(t)-target) < 0.001 {
			validCount++
		}
	}
	if validCount >= 3 {
		return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Great fraction writing!", FeedbackType: "success"}
	}
	return Result{IsCorrect: false, Message: "Try to write three different fractions equal to the target.", FeedbackType: "hint"}
}

func validateNumberLine(a, c json.RawMessage) Result {
	var pupil struct {
		Placement float64 `json:"placement"`
	}
	var correct struct {
		Target float64 `json:"target"`
	}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)

	tolerance := correct.Target * 0.05
	diff := math.Abs(pupil.Placement - correct.Target)

	if diff <= tolerance {
		return Result{
			IsCorrect: true, PartialCredit: 1.0,
			Message: fmt.Sprintf("Spot on! You placed %.0f — just %.0f away!", pupil.Placement, diff),
			FeedbackType: "success",
		}
	}
	if diff <= tolerance*2 {
		return Result{
			IsCorrect: false, PartialCredit: 0.5,
			Message: fmt.Sprintf("Close! You placed %.0f — %.0f away. That's within 10%%.", pupil.Placement, diff),
			FeedbackType: "partial",
		}
	}
	return Result{
		IsCorrect: false, PartialCredit: 0,
		Message: fmt.Sprintf("You placed %.0f. The target was %.0f. Try again!", pupil.Placement, correct.Target),
		FeedbackType: "hint",
	}
}

func validateColumnMethod(a, c json.RawMessage) Result {
	var pupil, correct map[string]interface{}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)

	answerCorrect := compareDigitSlices(pupil["answer"], correct["answer"])
	carryCorrect := true
	if cv, ok := correct["carry"]; ok {
		carryCorrect = compareDigitSlices(pupil["carry"], cv)
	}

	if answerCorrect && carryCorrect {
		return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Perfect column work!", FeedbackType: "success"}
	}
	if answerCorrect {
		// Correct answer digits — award full marks even if carry boxes differ
		return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Correct! Great column work.", FeedbackType: "success"}
	}
	return Result{IsCorrect: false, Message: "Check each digit — work from the ones column to the left.", FeedbackType: "hint"}
}

// compareDigitSlices converts both sides to []float64 before comparing so that
// JSON number type mismatches (int vs float64) don't cause false negatives.
func compareDigitSlices(a, b interface{}) bool {
	toFloats := func(v interface{}) []float64 {
		arr, ok := v.([]interface{})
		if !ok {
			return nil
		}
		out := make([]float64, len(arr))
		for i, el := range arr {
			switch n := el.(type) {
			case float64:
				out[i] = n
			case int:
				out[i] = float64(n)
			case json.Number:
				f, _ := n.Float64()
				out[i] = f
			}
		}
		return out
	}
	fa, fb := toFloats(a), toFloats(b)
	if len(fa) != len(fb) {
		return false
	}
	for i := range fa {
		if fa[i] != fb[i] {
			return false
		}
	}
	return true
}

func validateLongMultiplication(a, c json.RawMessage) Result {
	var pupil, correct map[string]interface{}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)

	if compareDigits(pupil["partial1"], correct["partial1"]) &&
		compareDigits(pupil["partial2"], correct["partial2"]) &&
		compareDigits(pupil["final"], correct["final"]) {
		return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Excellent long multiplication!", FeedbackType: "success"}
	}
	return Result{IsCorrect: false, Message: "Check each partial product and remember the placeholder zero.", FeedbackType: "hint"}
}

func validateBODMAS(a, c json.RawMessage) Result {
	var pupil struct {
		Steps []float64 `json:"steps"`
	}
	var correct struct {
		Steps []float64 `json:"steps"`
	}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)

	if len(pupil.Steps) != len(correct.Steps) {
		return Result{IsCorrect: false, Message: "Complete each step in order — brackets first!", FeedbackType: "hint"}
	}
	for i, v := range pupil.Steps {
		if math.Abs(v-correct.Steps[i]) > 0.001 {
			return Result{IsCorrect: false, Message: "Check your step — remember BODMAS order.", FeedbackType: "hint"}
		}
	}
	return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Brilliant order of operations!", FeedbackType: "success"}
}

func validateTimesTables(a, c json.RawMessage) Result {
	var pupil struct {
		Answer int `json:"answer"`
	}
	var correct struct {
		Answer int `json:"answer"`
	}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)

	if pupil.Answer == correct.Answer {
		return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Correct!", FeedbackType: "success"}
	}
	return Result{IsCorrect: false, Message: fmt.Sprintf("The answer is %d. Keep practising!", correct.Answer), FeedbackType: "hint"}
}

func validateAnalogClock(a, c json.RawMessage) Result {
	var pupil struct {
		Hour   int `json:"hour"`
		Minute int `json:"minute"`
	}
	var correct struct {
		Hour   int `json:"hour"`
		Minute int `json:"minute"`
	}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)

	if pupil.Hour == correct.Hour && pupil.Minute == correct.Minute {
		return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Perfect time!", FeedbackType: "success"}
	}
	return Result{
		IsCorrect: false,
		Message:   fmt.Sprintf("The correct time is %02d:%02d.", correct.Hour, correct.Minute),
		FeedbackType: "hint",
	}
}

func validateShapeMatrix(a, c json.RawMessage) Result {
	var pupil struct {
		Placements map[string]string `json:"placements"`
	}
	var correct struct {
		Placements map[string]string `json:"placements"`
	}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)

	for shape, zone := range correct.Placements {
		if pupil.Placements[shape] != zone {
			return Result{
				IsCorrect: false,
				Message:   fmt.Sprintf("Check where the %s belongs — read the labels carefully.", shape),
				FeedbackType: "hint",
			}
		}
	}
	return Result{IsCorrect: true, PartialCredit: 1.0, Message: "All shapes sorted correctly!", FeedbackType: "success"}
}

func validatePerimeterArea(a, c json.RawMessage) Result {
	var pupil struct {
		Count  int     `json:"count"`
		Answer float64 `json:"answer,omitempty"`
	}
	var correct struct {
		Count  int     `json:"count"`
		Answer float64 `json:"answer,omitempty"`
		Mode   string  `json:"mode"`
	}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)

	if correct.Mode == "count" {
		if pupil.Count == correct.Count {
			return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Great counting!", FeedbackType: "success"}
		}
		return Result{IsCorrect: false, Message: "Count again carefully.", FeedbackType: "hint"}
	}
	if math.Abs(pupil.Answer-correct.Answer) < 0.01 {
		return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Correct!", FeedbackType: "success"}
	}
	return Result{IsCorrect: false, Message: "Check your calculation.", FeedbackType: "hint"}
}

func validateLiveGraph(a, c json.RawMessage) Result {
	var pupil struct {
		Heights   map[string]int            `json:"heights"`
		Answers   map[string]interface{}    `json:"answers,omitempty"`
	}
	var correct struct {
		Heights map[string]int            `json:"heights"`
		Answers map[string]interface{}    `json:"answers,omitempty"`
	}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)

	for cat, h := range correct.Heights {
		if pupil.Heights[cat] != h {
			return Result{IsCorrect: false, Message: fmt.Sprintf("Check the height for %s.", cat), FeedbackType: "hint"}
		}
	}
	if len(correct.Answers) > 0 {
		for k, v := range correct.Answers {
			if fmt.Sprintf("%v", pupil.Answers[k]) != fmt.Sprintf("%v", v) {
				return Result{IsCorrect: false, Message: "Re-read the chart for your answer.", FeedbackType: "hint"}
			}
		}
	}
	return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Excellent data work!", FeedbackType: "success"}
}

func validatePictogram(a, c json.RawMessage) Result {
	var pupil struct {
		Counts map[string]float64 `json:"counts"`
	}
	var correct struct {
		Scale  float64            `json:"scale"`
		Data   map[string]float64 `json:"data"`
		Counts map[string]float64 `json:"counts"`
	}
	if err := json.Unmarshal(a, &pupil); err != nil || pupil.Counts == nil {
		return Result{IsCorrect: false, Message: "Place symbols for each category.", FeedbackType: "hint"}
	}
	if err := json.Unmarshal(c, &correct); err != nil {
		return Result{IsCorrect: false, Message: "Validation error", FeedbackType: "error"}
	}

	scale := correct.Scale
	if scale <= 0 {
		scale = 1
	}

	// Prefer data-driven validation; fall back to counts-only for legacy payloads
	categories := correct.Data
	if len(categories) == 0 && len(correct.Counts) > 0 {
		categories = make(map[string]float64)
		for cat, sym := range correct.Counts {
			categories[cat] = sym * scale
		}
	}
	if len(categories) == 0 {
		return Result{IsCorrect: false, Message: "Validation error", FeedbackType: "error"}
	}

	for cat, value := range categories {
		symbols, ok := pupil.Counts[cat]
		if !ok {
			return Result{IsCorrect: false, Message: fmt.Sprintf("Add symbols for %s.", cat), FeedbackType: "hint"}
		}
		if symbols <= 0 {
			return Result{IsCorrect: false, Message: fmt.Sprintf("You need at least one symbol for %s.", cat), FeedbackType: "hint"}
		}
		represented := symbols * scale
		if math.Abs(represented-value) > 0.01 {
			return Result{
				IsCorrect:    false,
				Message:      fmt.Sprintf("Check %s — %g symbol(s) × %g = %g, but the table shows %g.", cat, symbols, scale, represented, value),
				FeedbackType: "hint",
			}
		}
	}

	return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Pictogram complete!", FeedbackType: "success"}
}

func validateFractionVisualizer(a, c json.RawMessage) Result {
	var pupil struct {
		Numerator   int `json:"numerator"`
		Denominator int `json:"denominator"`
	}
	var correct struct {
		Numerator   int `json:"numerator"`
		Denominator int `json:"denominator"`
	}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)

	if pupil.Numerator == correct.Numerator && pupil.Denominator == correct.Denominator {
		return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Correct fraction!", FeedbackType: "success"}
	}
	return Result{IsCorrect: false, Message: "Shade the correct number of parts.", FeedbackType: "hint"}
}

func validateNumberBonds(a, c json.RawMessage) Result {
	var pupil map[string]interface{}
	var correct map[string]interface{}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)
	if ans, ok := pupil["answer"]; ok {
		if fmt.Sprintf("%v", ans) == fmt.Sprintf("%v", correct["answer"]) {
			return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Correct!", FeedbackType: "success"}
		}
	}
	if partners, ok := pupil["partners"]; ok {
		if fmt.Sprintf("%v", partners) == fmt.Sprintf("%v", correct["partners"]) {
			return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Correct bond!", FeedbackType: "success"}
		}
	}
	return Result{IsCorrect: false, Message: "Try again — what number completes the bond?", FeedbackType: "hint"}
}

func validateLongDivision(a, c json.RawMessage) Result {
	var pupil, correct map[string]interface{}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)
	if fmt.Sprintf("%v", pupil["quotient"]) == fmt.Sprintf("%v", correct["quotient"]) {
		pr, _ := pupil["remainder"].(float64)
		cr, _ := correct["remainder"].(float64)
		if int(pr) == int(cr) || correct["remainder"] == nil {
			return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Excellent division!", FeedbackType: "success"}
		}
	}
	return Result{IsCorrect: false, Message: "Check your quotient and remainder.", FeedbackType: "hint"}
}

func validateExplainMistake(a, c json.RawMessage) Result {
	var pupil struct {
		Explanation  string `json:"explanation"`
		CorrectAnswer string `json:"correct_answer"`
	}
	var correct struct {
		Keywords      []string `json:"keywords"`
		CorrectAnswer string   `json:"correct_answer"`
	}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)
	lower := strings.ToLower(pupil.Explanation)
	matched := 0
	for _, kw := range correct.Keywords {
		if strings.Contains(lower, strings.ToLower(kw)) {
			matched++
		}
	}
	ansOK := pupil.CorrectAnswer == "" || strings.TrimSpace(pupil.CorrectAnswer) == correct.CorrectAnswer
	if matched >= 1 && ansOK {
		return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Great reasoning!", FeedbackType: "success"}
	}
	if matched >= 1 {
		return Result{IsCorrect: false, PartialCredit: 0.5, Message: "Good explanation — check the correct answer.", FeedbackType: "partial"}
	}
	return Result{IsCorrect: false, Message: "Mention place value or how digits move when multiplying by 10.", FeedbackType: "hint"}
}

func validateRatioModule(a, c json.RawMessage) Result {
	var pupil, correct map[string]interface{}
	json.Unmarshal(a, &pupil)
	json.Unmarshal(c, &correct)
	if fmt.Sprintf("%v", pupil["answer"]) == fmt.Sprintf("%v", correct["answer"]) {
		return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Correct!", FeedbackType: "success"}
	}
	if fmt.Sprintf("%v", pupil["shares"]) == fmt.Sprintf("%v", correct["shares"]) {
		return Result{IsCorrect: true, PartialCredit: 1.0, Message: "Correct ratio!", FeedbackType: "success"}
	}
	return Result{IsCorrect: false, Message: "Check your ratio split.", FeedbackType: "hint"}
}

func toFloat(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	default:
		return 0
	}
}

func compareDigits(a, b interface{}) bool {
	return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
}

func parseFraction(s string) float64 {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, "/")
	if len(parts) != 2 {
		return -1
	}
	num, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	den, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err1 != nil || err2 != nil || den == 0 {
		return -1
	}
	return num / den
}
