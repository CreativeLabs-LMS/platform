package generator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Module struct {
	ID          uuid.UUID
	SubSkillKey string
	Strand      string
	YearGroup   int
	UIComponent string
}

type Generated struct {
	ID                   uuid.UUID
	ModuleID             uuid.UUID
	SubSkillKey          string
	UIComponent          string
	Difficulty           int
	QuestionData         json.RawMessage
	CorrectAnswerPayload json.RawMessage
	ScaffoldingHints     json.RawMessage
	Signature            string
}

type Service struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func (s *Service) LoadModules(ctx context.Context, yearGroup int, strand, subSkillKey string) ([]Module, error) {
	query := `
		SELECT cm.id, cm.sub_skill_key, cm.strand, cm.year_group,
		       COALESCE(
		         (SELECT iq.question_data->>'ui_component' FROM interactive_questions iq
		          WHERE iq.module_id = cm.id LIMIT 1),
		         ''
		       ) as ui_component
		FROM curriculum_modules cm
		WHERE cm.year_group <= $1`
	args := []interface{}{yearGroup + 1}
	argN := 2
	if strand != "" {
		query += fmt.Sprintf(` AND cm.strand = $%d`, argN)
		args = append(args, strand)
		argN++
	}
	if subSkillKey != "" {
		query += fmt.Sprintf(` AND cm.sub_skill_key = $%d`, argN)
		args = append(args, subSkillKey)
		argN++
	}
	_ = argN
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var modules []Module
	for rows.Next() {
		var m Module
		if rows.Scan(&m.ID, &m.SubSkillKey, &m.Strand, &m.YearGroup, &m.UIComponent) == nil && m.UIComponent != "" {
			modules = append(modules, m)
		}
	}
	return modules, nil
}

func (s *Service) GenerateBatch(ctx context.Context, modules []Module, count int, exclude map[string]bool, yearGroup int) ([]Generated, error) {
	if len(modules) == 0 {
		return nil, fmt.Errorf("no modules available")
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	result := make([]Generated, 0, count)

	for len(result) < count {
		m := modules[rng.Intn(len(modules))]
		difficulty := clampDifficulty(m.YearGroup, yearGroup, rng)
		var g *Generated
		for attempt := 0; attempt < 25; attempt++ {
			candidate := generateForModule(m, difficulty, rng)
			if candidate == nil {
				break
			}
			if exclude != nil && exclude[candidate.Signature] {
				continue
			}
			g = candidate
			break
		}
		if g == nil {
			continue
		}
		if err := s.persist(ctx, g); err != nil {
			return result, err
		}
		result = append(result, *g)
		if exclude != nil {
			exclude[g.Signature] = true
		}
	}
	return result, nil
}

func (s *Service) persist(ctx context.Context, g *Generated) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO interactive_questions (id, module_id, difficulty_rating, question_data, correct_answer_payload, scaffolding_hints)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, g.ID, g.ModuleID, g.Difficulty, g.QuestionData, g.CorrectAnswerPayload, g.ScaffoldingHints)
	return err
}

func clampDifficulty(moduleYear, pupilYear int, rng *rand.Rand) int {
	base := moduleYear
	if pupilYear > base {
		base = pupilYear
	}
	d := base - 2 + rng.Intn(3)
	if d < 1 {
		d = 1
	}
	if d > 5 {
		d = 5
	}
	return d
}

func sig(parts ...interface{}) string {
	h := sha256.New()
	for _, p := range parts {
		fmt.Fprintf(h, "%v|", p)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

func generateForModule(m Module, difficulty int, rng *rand.Rand) *Generated {
	switch m.UIComponent {
	case "Base10Blocks":
		return genBase10(m, difficulty, rng)
	case "FractionWall":
		return genFractionWall(m, difficulty, rng)
	case "NumberLineEstimator":
		return genNumberLine(m, difficulty, rng)
	case "ColumnMethod":
		return genColumnMethod(m, difficulty, rng)
	case "LongMultiplication":
		return genLongMult(m, difficulty, rng)
	case "BODMASSequencer":
		return genBODMAS(m, difficulty, rng)
	case "TimesTables":
		return genTimesTables(m, difficulty, rng)
	case "AnalogClock":
		return genClock(m, difficulty, rng)
	case "ShapeMatrix":
		return genShapeMatrix(m, difficulty, rng)
	case "PerimeterAreaGrid":
		return genPerimeterArea(m, difficulty, rng)
	case "LiveGraphBuilder":
		return genLiveGraph(m, difficulty, rng)
	case "PictogramBuilder":
		return genPictogram(m, difficulty, rng)
	case "FractionVisualizer":
		return genFractionViz(m, difficulty, rng)
	case "NumberBonds":
		return genNumberBonds(m, difficulty, rng)
	case "LongDivision":
		return genLongDivision(m, difficulty, rng)
	case "ExplainMistake":
		return genExplainMistake(m, difficulty, rng)
	case "RatioModule":
		return genRatioModule(m, difficulty, rng)
	default:
		return nil
	}
}

func genBase10(m Module, difficulty int, rng *rand.Rand) *Generated {
	var target int
	switch difficulty {
	case 1:
		target = rng.Intn(90) + 10
	case 2:
		target = rng.Intn(900) + 100
	case 3:
		target = rng.Intn(9000) + 1000
	default:
		target = rng.Intn(9000) + 100
		for target%10 == 0 && rng.Intn(2) == 0 {
			target = rng.Intn(900) + 100
		}
	}
	h, t, o := (target/100)%10, (target/10)%10, target%10
	th := target / 1000
	correct := map[string]interface{}{"target": target, "hundreds": h, "tens": t, "ones": o}
	if target >= 1000 {
		correct["thousands"] = th
	}
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "Base10Blocks",
		"prompt":       fmt.Sprintf("Build the number %d using Base 10 blocks.", target),
		"config":       map[string]interface{}{"target": target},
	})
	ca, _ := json.Marshal(correct)
	return newGen(m, difficulty, qd, ca, sig("b10", target))
}

func genFractionWall(m Module, difficulty int, rng *rand.Rand) *Generated {
	// Wider denominator pool at higher difficulties
	var dens []int
	switch {
	case difficulty <= 2:
		dens = []int{2, 3, 4}
	case difficulty == 3:
		dens = []int{2, 3, 4, 5, 6}
	default:
		dens = []int{2, 3, 4, 5, 6, 8, 10, 12}
	}
	d := dens[rng.Intn(len(dens))]
	num := rng.Intn(d-1) + 1
	target := float64(num) / float64(d)
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "FractionWall",
		"prompt":       fmt.Sprintf("Use the fraction wall to find fractions equal to %d/%d.", num, d),
		"config":       map[string]interface{}{"targetFraction": target},
	})
	ca, _ := json.Marshal(map[string]interface{}{"target": target, "require_multi_row": true})
	return newGen(m, difficulty, qd, ca, sig("fw", num, d))
}

func genNumberLine(m Module, difficulty int, rng *rand.Rand) *Generated {
	max := []int{10, 100, 1000, 10000}[min(difficulty-1, 3)]
	target := rng.Intn(max-1) + 1
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "NumberLineEstimator",
		"prompt":       fmt.Sprintf("Place %d on the number line.", target),
		"config":       map[string]interface{}{"min": 0, "max": max, "target": target},
	})
	ca, _ := json.Marshal(map[string]interface{}{"target": target})
	return newGen(m, difficulty, qd, ca, sig("nl", max, target))
}

func genColumnMethod(m Module, difficulty int, rng *rand.Rand) *Generated {
	op := "add"
	if difficulty >= 3 && rng.Intn(2) == 1 {
		op = "subtract"
	}
	var a, b int
	switch difficulty {
	case 1:
		a = rng.Intn(90) + 10
		b = rng.Intn(90) + 10
	case 2:
		a = rng.Intn(900) + 100
		b = rng.Intn(900) + 100
	case 3, 4:
		a = rng.Intn(9000) + 1000
		b = rng.Intn(9000) + 1000
	default:
		a = rng.Intn(9000) + 100
		b = rng.Intn(9000) + 100
	}
	if op == "subtract" && b > a {
		a, b = b, a
	}
	var sum int
	if op == "add" {
		sum = a + b
	} else {
		sum = a - b
	}
	cols := len(fmt.Sprintf("%d", sum))
	if cols < 3 {
		cols = 3
	}
	answer := columnAnswerDigits(sum, cols)
	carry := columnCarryDigits(a, b, cols)
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "ColumnMethod",
		"prompt":       fmt.Sprintf("Work out %d %s %d", a, map[string]string{"add": "+", "subtract": "−"}[op], b),
		"config":       map[string]interface{}{"operation": op, "operands": []int{a, b}, "columns": cols},
	})
	ca, _ := json.Marshal(map[string]interface{}{"answer": answer, "carry": carry})
	return newGen(m, difficulty, qd, ca, sig("col", op, a, b))
}

func columnAnswerDigits(n, cols int) []int {
	s := fmt.Sprintf("%0*d", cols, n)
	out := make([]int, cols)
	for i, c := range s {
		out[i] = int(c - '0')
	}
	return out
}

func columnCarryDigits(a, b, cols int) []int {
	// carry[i] = the carry digit written above column i (i=0 is most significant).
	// We work right-to-left (ones first) and propagate carry outward.
	carry := make([]int, cols)
	c := 0
	for pos := cols - 1; pos >= 0; pos-- {
		// Extract the digit at this column position
		place := 1
		for k := 0; k < cols-1-pos; k++ {
			place *= 10
		}
		da := (a / place) % 10
		db := (b / place) % 10
		sum := da + db + c
		c = sum / 10
		// The outgoing carry is written above the NEXT column to the left
		if pos > 0 && c > 0 {
			carry[pos-1] = c
		}
	}
	return carry
}

func genLongMult(m Module, difficulty int, rng *rand.Rand) *Generated {
	a := rng.Intn(900) + 100
	b := rng.Intn(88) + 12
	p1 := a * (b % 10)
	p2 := a * (b / 10 * 10)
	final := a * b
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "LongMultiplication",
		"prompt":       fmt.Sprintf("Calculate %d × %d", a, b),
		"config":       map[string]interface{}{"multiplicand": a, "multiplier": b},
	})
	ca, _ := json.Marshal(map[string]interface{}{
		"partial1": digitSlice(p1),
		"partial2": digitSlice(p2),
		"final":    digitSlice(final),
	})
	return newGen(m, difficulty, qd, ca, sig("lm", a, b))
}

func genBODMAS(m Module, difficulty int, rng *rand.Rand) *Generated {
	bracketA := rng.Intn(8) + 2
	bracketB := rng.Intn(8) + 2
	mul := rng.Intn(6) + 2
	div := rng.Intn(5) + 2
	sub := rng.Intn(10) + 5
	bSum := bracketA + bracketB
	mulRes := mul * bSum
	divRes := (rng.Intn(4) + 2) * div
	final := mulRes - divRes - sub
	if final < 0 {
		sub = 1
		final = mulRes - divRes - sub
	}
	steps := []float64{float64(bSum), float64(mulRes), float64(divRes), float64(divRes), float64(final), float64(final)}
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "BODMASSequencer",
		"prompt":       fmt.Sprintf("Solve: %d × (%d + %d) − %d ÷ %d − %d", mul, bracketA, bracketB, div*divRes, div, sub),
		"config": map[string]interface{}{
			"equation": fmt.Sprintf("%d × (%d + %d) − %d ÷ %d − %d", mul, bracketA, bracketB, div*divRes, div, sub),
			"steps":    []string{fmt.Sprintf("(%d + %d)", bracketA, bracketB), fmt.Sprintf("%d × %d", mul, bSum), fmt.Sprintf("%d − %d ÷ %d", mulRes, div*divRes, div), fmt.Sprintf("%d ÷ %d", div*divRes, div), fmt.Sprintf("%d − %d", mulRes-divRes, sub), fmt.Sprintf("%d", final)},
			"expectedSteps": steps,
		},
	})
	ca, _ := json.Marshal(map[string]interface{}{"steps": steps})
	return newGen(m, difficulty, qd, ca, sig("bod", mul, bracketA, bracketB, div, sub))
}

func genTimesTables(m Module, difficulty int, rng *rand.Rand) *Generated {
	a := rng.Intn(11) + 2
	b := rng.Intn(11) + 2
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "TimesTables",
		"prompt":       fmt.Sprintf("What is %d × %d?", a, b),
		"config":       map[string]interface{}{"table": a, "multiplier": b, "timeLimit": 6},
	})
	ca, _ := json.Marshal(map[string]interface{}{"answer": a * b})
	return newGen(m, difficulty, qd, ca, sig("tt", a, b))
}

func genClock(m Module, difficulty int, rng *rand.Rand) *Generated {
	hour := rng.Intn(12) + 1
	minute := []int{0, 15, 30, 45}[rng.Intn(4)]
	if difficulty >= 4 {
		minute = rng.Intn(60)
	}
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "AnalogClock",
		"prompt":       fmt.Sprintf("Set the clock to %02d:%02d", hour, minute),
		"config":       map[string]interface{}{"type": "any_minute", "snapMinutes": 1},
	})
	ca, _ := json.Marshal(map[string]interface{}{"hour": hour, "minute": minute})
	return newGen(m, difficulty, qd, ca, sig("clk", hour, minute))
}

func genShapeMatrix(m Module, difficulty int, rng *rand.Rand) *Generated {
	_ = difficulty
	allShapes := []string{"square", "rhombus", "right-angled triangle", "equilateral triangle", "rectangle", "kite"}
	rng.Shuffle(len(allShapes), func(i, j int) { allShapes[i], allShapes[j] = allShapes[j], allShapes[i] })
	count := 3 + rng.Intn(2)
	shapes := allShapes[:count]
	placements := map[string]string{
		"square": "quad_yes_right_yes", "rhombus": "quad_yes_right_no",
		"right-angled triangle": "quad_no_right_yes", "equilateral triangle": "quad_no_right_no",
		"rectangle": "quad_yes_right_yes", "kite": "quad_yes_right_no",
	}
	selected := map[string]string{}
	for _, sh := range shapes {
		selected[sh] = placements[sh]
	}
	mode := "carroll"
	if difficulty >= 3 && rng.Intn(2) == 1 {
		mode = "venn"
	}
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "ShapeMatrix",
		"prompt":       map[string]string{"carroll": "Sort the shapes into the Carroll diagram.", "venn": "Sort the shapes into the Venn diagram."}[mode],
		"config": map[string]interface{}{
			"mode":   mode,
			"shapes": shapes,
		},
	})
	ca, _ := json.Marshal(map[string]interface{}{"placements": selected})
	return newGen(m, difficulty, qd, ca, sig("shape", shapes))
}

func genPerimeterArea(m Module, difficulty int, rng *rand.Rand) *Generated {
	w := rng.Intn(5) + 2
	h := rng.Intn(5) + 2
	mode := "area"
	if difficulty >= 2 && rng.Intn(2) == 1 {
		mode = "perimeter"
	}
	area := w * h
	perim := 2 * (w + h)
	prompt := fmt.Sprintf("Count the area of this %d×%d rectangle in cm².", w, h)
	answer := area
	if mode == "perimeter" {
		prompt = fmt.Sprintf("Trace the perimeter of this %d×%d rectangle. How many cm around the edge?", w, h)
		answer = perim
	}
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "PerimeterAreaGrid",
		"prompt":       prompt,
		"config":       map[string]interface{}{"mode": mode, "shape": "rectangle", "width": w, "height": h},
	})
	ca, _ := json.Marshal(map[string]interface{}{"mode": mode, "count": answer, "answer": answer})
	return newGen(m, difficulty, qd, ca, sig("pa", mode, w, h))
}

func genLiveGraph(m Module, difficulty int, rng *rand.Rand) *Generated {
	_ = difficulty
	cats := []string{"Apple", "Banana", "Orange", "Grape"}
	data := map[string]int{}
	for _, c := range cats {
		data[c] = rng.Intn(8) + 2
	}
	fewest := cats[0]
	fewestVal := data[cats[0]]
	for _, c := range cats[1:] {
		if data[c] < fewestVal {
			fewest = c
			fewestVal = data[c]
		}
	}
	total := 0
	for _, v := range data {
		total += v
	}
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "LiveGraphBuilder",
		"prompt":       "Build a bar chart from the data table.",
		"config":       map[string]interface{}{"categories": cats, "data": data, "maxY": 10},
	})
	ca, _ := json.Marshal(map[string]interface{}{
		"heights": data,
		"answers": map[string]interface{}{
			"more_apple_banana": abs(data[cats[0]] - data[cats[1]]),
			"total":             total,
			"fewest":            fewest,
		},
	})
	return newGen(m, difficulty, qd, ca, sig("lg", data))
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func genPictogram(m Module, difficulty int, rng *rand.Rand) *Generated {
	scale := 2
	if difficulty >= 4 {
		scale = []int{2, 5, 10}[rng.Intn(3)]
	}
	cats := []string{"Dogs", "Cats", "Fish", "Birds"}[:3+rng.Intn(2)]
	data := map[string]int{}
	counts := map[string]float64{}
	for _, c := range cats {
		v := (rng.Intn(6) + 1) * scale
		data[c] = v
		counts[c] = float64(v) / float64(scale)
	}
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "PictogramBuilder",
		"prompt":       fmt.Sprintf("Build a pictogram. Each star = %d votes.", scale),
		"config":       map[string]interface{}{"scale": scale, "unit": "votes", "categories": cats, "data": data},
	})
	ca, _ := json.Marshal(map[string]interface{}{"counts": counts, "scale": scale, "data": data})
	return newGen(m, difficulty, qd, ca, sig("pic", scale, data))
}

func genNumberBonds(m Module, difficulty int, rng *rand.Rand) *Generated {
	var target int
	switch difficulty {
	case 1:
		target = 10
	case 2:
		target = 20
	case 3:
		targets := []int{50, 100}
		target = targets[rng.Intn(len(targets))]
	default:
		targets := []int{100, 500, 1000}
		target = targets[rng.Intn(len(targets))]
	}
	given := rng.Intn(target-1) + 1
	partner := target - given
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "NumberBonds",
		"prompt":       fmt.Sprintf("What pairs with %d to make %d?", given, target),
		"config":       map[string]interface{}{"target": target, "given": given},
	})
	ca, _ := json.Marshal(map[string]interface{}{"partners": []int{partner}})
	return newGen(m, difficulty, qd, ca, sig("nb", target, given))
}

func genLongDivision(m Module, difficulty int, rng *rand.Rand) *Generated {
	divisor := rng.Intn(88) + 12
	quotient := rng.Intn(20) + 5
	dividend := divisor*quotient + rng.Intn(divisor-1)
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "LongDivision",
		"prompt":       fmt.Sprintf("Calculate %d ÷ %d", dividend, divisor),
		"config":       map[string]interface{}{"dividend": dividend, "divisor": divisor},
	})
	ca, _ := json.Marshal(map[string]interface{}{
		"quotient":  digitSlice(quotient),
		"remainder": dividend % divisor,
	})
	return newGen(m, difficulty, qd, ca, sig("ld", dividend, divisor))
}

func genExplainMistake(m Module, difficulty int, rng *rand.Rand) *Generated {
	_ = difficulty
	worked := "4.5 × 10 = 4.50"
	keywords := []string{"digits move", "place value", "ten times"}
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "ExplainMistake",
		"prompt":       "Zara wrote 4.5 × 10 = 4.50. Explain the mistake and give the correct answer.",
		"config": map[string]interface{}{
			"worked": worked, "correctAnswer": "45", "keywords": keywords,
		},
	})
	ca, _ := json.Marshal(map[string]interface{}{"keywords": keywords, "correct_answer": "45"})
	return newGen(m, difficulty, qd, ca, sig("em", worked))
}

func genRatioModule(m Module, difficulty int, rng *rand.Rand) *Generated {
	if m.SubSkillKey == "fractions.percentages" || rng.Intn(2) == 0 {
		val := (rng.Intn(9) + 2) * 10
		pct := []int{10, 25, 50, 75}[rng.Intn(4)]
		ans := val * pct / 100
		qd, _ := json.Marshal(map[string]interface{}{
			"ui_component": "RatioModule",
			"prompt":       fmt.Sprintf("What is %d%% of %d?", pct, val),
			"config":       map[string]interface{}{"mode": "percentage", "value": val, "percent": pct},
		})
		ca, _ := json.Marshal(map[string]interface{}{"answer": ans})
		return newGen(m, difficulty, qd, ca, sig("pct", val, pct))
	}
	total := (rng.Intn(5) + 2) * 12
	a := rng.Intn(3) + 1
	b := rng.Intn(3) + 1
	shareA := total * a / (a + b)
	shareB := total - shareA
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "RatioModule",
		"prompt":       fmt.Sprintf("Share %d in the ratio %d:%d", total, a, b),
		"config":       map[string]interface{}{"mode": "ratio", "total": total, "parts": []int{a, b}},
	})
	ca, _ := json.Marshal(map[string]interface{}{"shares": []int{shareA, shareB}})
	return newGen(m, difficulty, qd, ca, sig("ratio", total, a, b))
}

func genFractionViz(m Module, difficulty int, rng *rand.Rand) *Generated {
	denom := []int{2, 3, 4, 5, 6, 8}[rng.Intn(6)]
	num := rng.Intn(denom-1) + 1
	qd, _ := json.Marshal(map[string]interface{}{
		"ui_component": "FractionVisualizer",
		"prompt":       fmt.Sprintf("Shade %d/%d of the shape.", num, denom),
		"config":       map[string]interface{}{"denominator": denom, "targetNumerator": num},
	})
	ca, _ := json.Marshal(map[string]interface{}{"numerator": num, "denominator": denom})
	return newGen(m, difficulty, qd, ca, sig("fv", num, denom))
}

func newGen(m Module, difficulty int, qd, ca json.RawMessage, signature string) *Generated {
	return &Generated{
		ID:                   uuid.New(),
		ModuleID:             m.ID,
		SubSkillKey:          m.SubSkillKey,
		UIComponent:          m.UIComponent,
		Difficulty:           difficulty,
		QuestionData:         qd,
		CorrectAnswerPayload: ca,
		ScaffoldingHints:     json.RawMessage(`[]`),
		Signature:            signature,
	}
}

func digits(n, width int) []int {
	s := fmt.Sprintf("%0*d", width, n)
	out := make([]int, len(s))
	for i, c := range s {
		out[i] = int(c - '0')
	}
	return out
}

func digitSlice(n int) []int {
	s := fmt.Sprintf("%d", n)
	out := make([]int, len(s))
	for i, c := range s {
		out[i] = int(c - '0')
	}
	return out
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
