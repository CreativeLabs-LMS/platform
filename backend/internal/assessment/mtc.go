package assessment

import (
	"fmt"
	"sort"
	"strings"
)

type FactResult struct {
	FactorA         int  `json:"factor_a"`
	FactorB         int  `json:"factor_b"`
	IsCorrect       bool `json:"is_correct"`
	ResponseTimeMs  *int `json:"response_time_ms,omitempty"`
}

type FactAggregate struct {
	FactorA    int     `json:"factor_a"`
	FactorB    int     `json:"factor_b"`
	Attempts   int     `json:"attempts"`
	Correct    int     `json:"correct"`
	Accuracy   float64 `json:"accuracy"`
	AvgTimeMs  *int    `json:"avg_time_ms,omitempty"`
}

type PatternInsight struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
}

type PracticeTarget struct {
	FactorA int    `json:"factor_a"`
	FactorB int    `json:"factor_b"`
	Label   string `json:"label"`
	Reason  string `json:"reason"`
}

type MTCAssessment struct {
	Summary         string           `json:"summary"`
	OverallAccuracy float64          `json:"overall_accuracy"`
	WeakFacts       []FactAggregate  `json:"weak_facts"`
	StrongFacts     []FactAggregate  `json:"strong_facts"`
	Patterns        []PatternInsight `json:"patterns"`
	PracticePlan    []PracticeTarget `json:"practice_plan"`
	Recommendations []string         `json:"recommendations"`
}

func AggregateFacts(results []FactResult) map[string]FactAggregate {
	agg := map[string]FactAggregate{}
	for _, r := range results {
		key := fmt.Sprintf("%d-%d", r.FactorA, r.FactorB)
		cur := agg[key]
		cur.FactorA = r.FactorA
		cur.FactorB = r.FactorB
		cur.Attempts++
		if r.IsCorrect {
			cur.Correct++
		}
		if r.ResponseTimeMs != nil {
			if cur.AvgTimeMs == nil {
				v := *r.ResponseTimeMs
				cur.AvgTimeMs = &v
			} else {
				v := (*cur.AvgTimeMs*(cur.Attempts-1) + *r.ResponseTimeMs) / cur.Attempts
				cur.AvgTimeMs = &v
			}
		}
		if cur.Attempts > 0 {
			cur.Accuracy = float64(cur.Correct) / float64(cur.Attempts) * 100
		}
		agg[key] = cur
	}
	return agg
}

func AnalyzeMTC(results []FactResult, yearGroup int) MTCAssessment {
	aggMap := AggregateFacts(results)
	aggList := make([]FactAggregate, 0, len(aggMap))
	totalAttempts, totalCorrect := 0, 0
	for _, a := range aggMap {
		aggList = append(aggList, a)
		totalAttempts += a.Attempts
		totalCorrect += a.Correct
	}

	sort.Slice(aggList, func(i, j int) bool {
		if aggList[i].Accuracy == aggList[j].Accuracy {
			return aggList[i].FactorA*100+aggList[i].FactorB < aggList[j].FactorA*100+aggList[j].FactorB
		}
		return aggList[i].Accuracy < aggList[j].Accuracy
	})

	overall := 0.0
	if totalAttempts > 0 {
		overall = float64(totalCorrect) / float64(totalAttempts) * 100
	}

	var weak, strong []FactAggregate
	for _, a := range aggList {
		if a.Attempts == 0 {
			continue
		}
		if a.Accuracy < 80 {
			weak = append(weak, a)
		}
		if a.Accuracy >= 80 && a.Attempts >= 1 {
			strong = append(strong, a)
		}
	}
	sort.Slice(strong, func(i, j int) bool { return strong[i].Accuracy > strong[j].Accuracy })

	patterns := detectPatterns(aggList)
	plan := buildPracticePlan(weak, patterns)
	recs := buildRecommendations(weak, patterns, yearGroup, overall)

	summary := fmt.Sprintf(
		"Across recent MTC practice, accuracy is %.0f%%. %d fact(s) need targeted practice.",
		overall, len(weak),
	)
	if len(weak) == 0 {
		summary = fmt.Sprintf("Strong performance — %.0f%% accuracy across tested facts. Keep consolidating with timed checks.", overall)
	}

	return MTCAssessment{
		Summary:         summary,
		OverallAccuracy: overall,
		WeakFacts:       emptyFacts(weak),
		StrongFacts:     emptyFacts(topN(strong, 5)),
		Patterns:        emptyPatterns(patterns),
		PracticePlan:    emptyPlan(plan),
		Recommendations: emptyStrings(recs),
	}
}

func emptyFacts(s []FactAggregate) []FactAggregate {
	if s == nil {
		return []FactAggregate{}
	}
	return s
}

func emptyPatterns(s []PatternInsight) []PatternInsight {
	if s == nil {
		return []PatternInsight{}
	}
	return s
}

func emptyPlan(s []PracticeTarget) []PracticeTarget {
	if s == nil {
		return []PracticeTarget{}
	}
	return s
}

func emptyStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func detectPatterns(facts []FactAggregate) []PatternInsight {
	rowWeak := map[int]int{}
	colWeak := map[int]int{}
	for _, f := range facts {
		if f.Accuracy < 60 {
			rowWeak[f.FactorA]++
			colWeak[f.FactorB]++
		}
	}

	var patterns []PatternInsight
	for table, count := range rowWeak {
		if count >= 2 {
			patterns = append(patterns, PatternInsight{
				Type:        "weak_table",
				Description: fmt.Sprintf("×%d row has %d struggling facts", table, count),
				Severity:    severity(count),
			})
		}
	}
	for mult, count := range colWeak {
		if count >= 2 {
			patterns = append(patterns, PatternInsight{
				Type:        "weak_multiplier",
				Description: fmt.Sprintf("Multiplying by %d appears in %d weak facts", mult, count),
				Severity:    severity(count),
			})
		}
	}

	highTables := 0
	for table, count := range rowWeak {
		if table >= 7 && count >= 1 {
			highTables++
		}
	}
	if highTables >= 2 {
		patterns = append(patterns, PatternInsight{
			Type:        "higher_tables",
			Description: "Higher tables (×7–×12) are a recurring difficulty area",
			Severity:    "high",
		})
	}

	sort.Slice(patterns, func(i, j int) bool {
		order := map[string]int{"high": 0, "medium": 1, "low": 2}
		return order[patterns[i].Severity] < order[patterns[j].Severity]
	})
	return patterns
}

func buildPracticePlan(weak []FactAggregate, patterns []PatternInsight) []PracticeTarget {
	plan := make([]PracticeTarget, 0, 8)
	seen := map[string]bool{}

	add := func(a, b int, reason string) {
		key := fmt.Sprintf("%d-%d", a, b)
		if seen[key] || len(plan) >= 8 {
			return
		}
		seen[key] = true
		plan = append(plan, PracticeTarget{
			FactorA: a, FactorB: b,
			Label:  fmt.Sprintf("%d × %d", a, b),
			Reason: reason,
		})
	}

	for _, f := range weak {
		if f.Accuracy < 60 {
			add(f.FactorA, f.FactorB, fmt.Sprintf("%.0f%% accuracy — priority fact", f.Accuracy))
		}
	}
	for _, p := range patterns {
		if p.Type == "weak_table" && len(plan) < 8 {
			var table int
			fmt.Sscanf(p.Description, "×%d row", &table)
			for _, b := range []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12} {
				add(table, b, "Strengthen whole ×"+fmt.Sprint(table)+" row")
			}
		}
	}
	return plan
}

func buildRecommendations(weak []FactAggregate, patterns []PatternInsight, yearGroup int, overall float64) []string {
	var recs []string
	if overall < 60 {
		recs = append(recs, "Start with 5-minute daily bursts on the weakest 3 facts before full MTC checks.")
	}
	if len(weak) > 0 {
		labels := make([]string, 0, 3)
		for i, f := range weak {
			if i >= 3 {
				break
			}
			labels = append(labels, fmt.Sprintf("%d×%d", f.FactorA, f.FactorB))
		}
		recs = append(recs, "Focus next session on: "+strings.Join(labels, ", ")+".")
	}
	for _, p := range patterns {
		if p.Severity == "high" {
			recs = append(recs, p.Description+" — use chanting and skip-counting warm-ups.")
		}
	}
	if yearGroup >= 4 && overall < 80 {
		recs = append(recs, "Year 4 MTC expects 25 questions in 6 seconds each — practise under time pressure once facts are secure.")
	}
	if len(recs) == 0 {
		recs = append(recs, "Maintain fluency with one timed MTC check per week.")
	}
	return recs
}

func severity(count int) string {
	if count >= 4 {
		return "high"
	}
	if count >= 2 {
		return "medium"
	}
	return "low"
}

func topN(items []FactAggregate, n int) []FactAggregate {
	if len(items) <= n {
		return items
	}
	return items[:n]
}
