-- Teacher manual marking + full NC objective coverage

ALTER TABLE answer_events
  ADD COLUMN IF NOT EXISTS needs_teacher_mark BOOLEAN DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS teacher_marked BOOLEAN DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS teacher_mark_correct BOOLEAN,
  ADD COLUMN IF NOT EXISTS teacher_feedback TEXT;

CREATE INDEX IF NOT EXISTS idx_answer_events_marking
  ON answer_events(needs_teacher_mark, teacher_marked)
  WHERE needs_teacher_mark = TRUE AND teacher_marked = FALSE;

-- ── Year 1 ──
INSERT INTO curriculum_modules (id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage) VALUES
('c0000000-0000-0000-0000-000000000104', 'place_value', 'place_value.count_to_100', 1, 'Count to 100', 'Count to and across 100, forwards and backwards', 'concrete'),
('c0000000-0000-0000-0000-000000000105', 'place_value', 'place_value.compare_numbers', 1, 'Compare Numbers', 'Identify whether a number is greater or less than another', 'concrete'),
('c0000000-0000-0000-0000-000000000106', 'arithmetic', 'arithmetic.doubles_halves', 1, 'Doubles and Halves', 'Recall doubles and halves of numbers to 10', 'concrete')
ON CONFLICT (sub_skill_key) DO NOTHING;

-- ── Year 2 ──
INSERT INTO curriculum_modules (id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage) VALUES
('c0000000-0000-0000-0000-000000000204', 'arithmetic', 'arithmetic.times_2_5_10', 2, '×2, ×5, ×10', 'Recall multiplication facts for 2, 5 and 10', 'abstract'),
('c0000000-0000-0000-0000-000000000205', 'measurement', 'measurement.money_coins', 2, 'Money — Coins', 'Recognise and use symbols for pounds and pence', 'concrete'),
('c0000000-0000-0000-0000-000000000206', 'fractions', 'fractions.unit_fractions', 2, 'Unit Fractions', 'Recognise, find, name and write unit fractions', 'concrete'),
('c0000000-0000-0000-0000-000000000207', 'geometry', 'geometry.properties_2d', 2, '2D Shape Properties', 'Identify properties of 2-D shapes including symmetry', 'pictorial')
ON CONFLICT (sub_skill_key) DO NOTHING;

-- ── Year 3 ──
INSERT INTO curriculum_modules (id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage) VALUES
('c0000000-0000-0000-0000-000000000301', 'arithmetic', 'arithmetic.mental_add_sub', 3, 'Mental Add & Subtract', 'Add and subtract numbers mentally', 'abstract'),
('c0000000-0000-0000-0000-000000000302', 'fractions', 'fractions.compare_order', 3, 'Compare Fractions', 'Compare and order unit fractions and fractions with same denominator', 'pictorial'),
('c0000000-0000-0000-0000-000000000303', 'measurement', 'measurement.length_mm_cm', 3, 'Length (mm, cm, m)', 'Measure, compare, add and subtract lengths', 'concrete')
ON CONFLICT (sub_skill_key) DO NOTHING;

-- ── Year 4 ──
INSERT INTO curriculum_modules (id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage) VALUES
('c0000000-0000-0000-0000-000000000404', 'place_value', 'place_value.four_digit', 4, 'Four-digit Place Value', 'Recognise place value of each digit in a four-digit number', 'concrete'),
('c0000000-0000-0000-0000-000000000405', 'arithmetic', 'arithmetic.column_subtraction', 4, 'Column Subtraction', 'Subtract numbers with up to 4 digits using formal written methods', 'abstract'),
('c0000000-0000-0000-0000-000000000406', 'arithmetic', 'arithmetic.short_division', 4, 'Short Division', 'Divide numbers up to 3 digits by a one-digit number', 'abstract'),
('c0000000-0000-0000-0000-000000000407', 'fractions', 'fractions.add_same_denom', 4, 'Add Fractions (same denominator)', 'Add and subtract fractions with the same denominator', 'pictorial'),
('c0000000-0000-0000-0000-000000000408', 'geometry', 'geometry.angles_right', 4, 'Right Angles', 'Compare and classify angles including right angles', 'pictorial'),
('c0000000-0000-0000-0000-000000000409', 'statistics', 'statistics.line_graphs', 4, 'Line Graphs', 'Interpret and present discrete data using line graphs', 'pictorial')
ON CONFLICT (sub_skill_key) DO NOTHING;

-- ── Year 5 ──
INSERT INTO curriculum_modules (id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage) VALUES
('c0000000-0000-0000-0000-000000000502', 'fractions', 'fractions.add_diff_denom', 5, 'Add Fractions (different denominators)', 'Add and subtract fractions with different denominators', 'pictorial'),
('c0000000-0000-0000-0000-000000000503', 'fractions', 'fractions.improper_mixed', 5, 'Improper & Mixed Numbers', 'Convert between improper fractions and mixed numbers', 'pictorial'),
('c0000000-0000-0000-0000-000000000504', 'geometry', 'geometry.volume', 5, 'Volume', 'Estimate and calculate volume of cubes and cuboids', 'concrete'),
('c0000000-0000-0000-0000-000000000505', 'geometry', 'geometry.angles_measure', 5, 'Measure Angles', 'Know angles are measured in degrees; estimate and compare acute, obtuse and reflex', 'pictorial'),
('c0000000-0000-0000-0000-000000000506', 'measurement', 'measurement.conversion', 5, 'Unit Conversion', 'Convert between different units of metric measure', 'abstract')
ON CONFLICT (sub_skill_key) DO NOTHING;

-- ── Year 6 ──
INSERT INTO curriculum_modules (id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage) VALUES
('c0000000-0000-0000-0000-000000000604', 'fractions', 'fractions.divide_fractions', 6, 'Divide Fractions', 'Divide proper fractions by whole numbers', 'abstract'),
('c0000000-0000-0000-0000-000000000605', 'algebra', 'algebra.simple_formulae', 6, 'Simple Formulae', 'Use simple formulae and express missing number problems algebraically', 'abstract'),
('c0000000-0000-0000-0000-000000000606', 'statistics', 'statistics.pie_charts', 6, 'Pie Charts', 'Interpret and construct pie charts and line graphs', 'pictorial'),
('c0000000-0000-0000-0000-000000000607', 'measurement', 'measurement.imperial_metric', 6, 'Imperial & Metric', 'Convert between miles and kilometres; pounds and kilograms', 'abstract')
ON CONFLICT (sub_skill_key) DO NOTHING;

-- Seed questions (one per module for ui_component discovery)
INSERT INTO interactive_questions (id, module_id, difficulty_rating, question_data, correct_answer_payload, scaffolding_hints) VALUES
('d0000000-0000-0000-0000-000000000104', 'c0000000-0000-0000-0000-000000000104', 1, '{"ui_component":"NumberBonds","prompt":"What comes after 99?","config":{"target":100,"given":99,"mode":"sum"}}', '{"answer":100}', '[]'),
('d0000000-0000-0000-0000-000000000105', 'c0000000-0000-0000-0000-000000000105', 1, '{"ui_component":"NumberLineEstimator","prompt":"Which is bigger: 45 or 54? Place 45.","config":{"min":0,"max":100,"target":45}}', '{"target":45}', '[]'),
('d0000000-0000-0000-0000-000000000106', 'c0000000-0000-0000-0000-000000000106', 1, '{"ui_component":"NumberBonds","prompt":"Double 6","config":{"target":12,"given":6,"mode":"sum"}}', '{"answer":12}', '[]'),
('d0000000-0000-0000-0000-000000000204', 'c0000000-0000-0000-0000-000000000204', 2, '{"ui_component":"TimesTables","prompt":"What is 5 × 10?","config":{"table":5,"multiplier":10,"timeLimit":10}}', '{"answer":50}', '[]'),
('d0000000-0000-0000-0000-000000000205', 'c0000000-0000-0000-0000-000000000205', 2, '{"ui_component":"ColumnMethod","prompt":"How much is 3 coins of 50p?","config":{"operation":"add","operands":[50,100],"columns":3}}', '{"answer":[5,0],"carry":[]}', '[]'),
('d0000000-0000-0000-0000-000000000206', 'c0000000-0000-0000-0000-000000000206', 2, '{"ui_component":"FractionVisualizer","prompt":"Shade 1/4 of the bar","config":{"numerator":1,"denominator":4}}', '{"numerator":1,"denominator":4}', '[]'),
('d0000000-0000-0000-0000-000000000207', 'c0000000-0000-0000-0000-000000000207', 2, '{"ui_component":"ShapeMatrix","prompt":"Sort shapes by quadrilateral property","config":{"mode":"carroll","shapes":["square","equilateral triangle"]}}', '{"placements":{"square":"quad_yes_right_yes","equilateral triangle":"quad_no_right_no"}}', '[]'),
('d0000000-0000-0000-0000-000000000301', 'c0000000-0000-0000-0000-000000000301', 2, '{"ui_component":"NumberBonds","prompt":"45 + 30","config":{"target":75,"given":45,"mode":"sum"}}', '{"answer":75}', '[]'),
('d0000000-0000-0000-0000-000000000302', 'c0000000-0000-0000-0000-000000000302', 2, '{"ui_component":"FractionWall","prompt":"Find fractions equal to 1/3","config":{"targetFraction":0.333}}', '{"target":0.333,"require_multi_row":true}', '[]'),
('d0000000-0000-0000-0000-000000000303', 'c0000000-0000-0000-0000-000000000303', 2, '{"ui_component":"NumberLineEstimator","prompt":"Place 150 cm on a metre line (0–300 cm)","config":{"min":0,"max":300,"target":150}}', '{"target":150}', '[]'),
('d0000000-0000-0000-0000-000000000404', 'c0000000-0000-0000-0000-000000000404', 3, '{"ui_component":"Base10Blocks","prompt":"Build 4,582","config":{"target":4582}}', '{"target":4582,"thousands":4,"hundreds":5,"tens":8,"ones":2}', '[]'),
('d0000000-0000-0000-0000-000000000405', 'c0000000-0000-0000-0000-000000000405', 3, '{"ui_component":"ColumnMethod","prompt":"502 − 167","config":{"operation":"subtract","operands":[502,167],"columns":3}}', '{"answer":[5,3,5],"carry":[]}', '[]'),
('d0000000-0000-0000-0000-000000000406', 'c0000000-0000-0000-0000-000000000406', 3, '{"ui_component":"LongDivision","prompt":"84 ÷ 7","config":{"dividend":84,"divisor":7}}', '{"quotient":[1,2],"remainder":0}', '[]'),
('d0000000-0000-0000-0000-000000000407', 'c0000000-0000-0000-0000-000000000407', 3, '{"ui_component":"FractionVisualizer","prompt":"Shade 2/5 + 1/5 = ?","config":{"numerator":3,"denominator":5}}', '{"numerator":3,"denominator":5}', '[]'),
('d0000000-0000-0000-0000-000000000408', 'c0000000-0000-0000-0000-000000000408', 3, '{"ui_component":"ShapeMatrix","prompt":"Classify shapes with right angles","config":{"mode":"venn","shapes":["square","right-angled triangle"]}}', '{"placements":{"square":"quad_yes_right_yes","right-angled triangle":"quad_no_right_yes"}}', '[]'),
('d0000000-0000-0000-0000-000000000409', 'c0000000-0000-0000-0000-000000000409', 3, '{"ui_component":"LiveGraphBuilder","prompt":"Build a line graph from the table","config":{"mode":"line","categories":["Mon","Tue"],"data":{"Mon":3,"Tue":5}}}', '{"data":{"Mon":3,"Tue":5}}', '[]'),
('d0000000-0000-0000-0000-000000000502', 'c0000000-0000-0000-0000-000000000502', 4, '{"ui_component":"FractionWall","prompt":"Find equivalent fractions for 2/3","config":{"targetFraction":0.667}}', '{"target":0.667,"require_multi_row":true}', '[]'),
('d0000000-0000-0000-0000-000000000503', 'c0000000-0000-0000-0000-000000000503', 4, '{"ui_component":"FractionVisualizer","prompt":"Shade 1 1/4 as an improper fraction (5/4)","config":{"numerator":5,"denominator":4}}', '{"numerator":5,"denominator":4}', '[]'),
('d0000000-0000-0000-0000-000000000504', 'c0000000-0000-0000-0000-000000000504', 4, '{"ui_component":"PerimeterAreaGrid","prompt":"Volume of 3×4×2 cuboid (count cubes)","config":{"mode":"area","shape":"rectangle","width":4,"height":3}}', '{"mode":"area","count":12,"answer":24}', '[]'),
('d0000000-0000-0000-0000-000000000505', 'c0000000-0000-0000-0000-000000000505', 4, '{"ui_component":"ShapeMatrix","prompt":"Sort acute vs right angles","config":{"mode":"carroll","shapes":["square","rhombus"]}}', '{"placements":{}}', '[]'),
('d0000000-0000-0000-0000-000000000506', 'c0000000-0000-0000-0000-000000000506', 4, '{"ui_component":"RatioModule","prompt":"Convert 2.5 km to metres","config":{"mode":"percentage","value":2500,"percent":100}}', '{"answer":2500}', '[]'),
('d0000000-0000-0000-0000-000000000604', 'c0000000-0000-0000-0000-000000000604', 5, '{"ui_component":"FractionVisualizer","prompt":"1/3 ÷ 2 = ?","config":{"numerator":1,"denominator":6}}', '{"numerator":1,"denominator":6}', '[]'),
('d0000000-0000-0000-0000-000000000605', 'c0000000-0000-0000-0000-000000000605', 5, '{"ui_component":"BODMASSequencer","prompt":"If n + 5 = 12, find n","config":{"equation":"n + 5 = 12","steps":["n + 5","12"],"expectedSteps":[7,7]}}', '{"steps":[7,7]}', '[]'),
('d0000000-0000-0000-0000-000000000606', 'c0000000-0000-0000-0000-000000000606', 5, '{"ui_component":"PictogramBuilder","prompt":"Build a pie-style pictogram","config":{"categories":["Red","Blue"],"values":{"Red":3,"Blue":2},"scale":1}}', '{"counts":{"Red":3,"Blue":2}}', '[]'),
('d0000000-0000-0000-0000-000000000607', 'c0000000-0000-0000-0000-000000000607', 5, '{"ui_component":"RatioModule","prompt":"5 miles ≈ 8 km. How many km is 10 miles?","config":{"mode":"ratio","total":16,"parts":[2,1]}}', '{"shares":[16,8]}', '[]')
ON CONFLICT (id) DO NOTHING;
