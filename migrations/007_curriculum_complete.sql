-- Full NC Y1–Y6 curriculum expansion + intervention groups + sample assessments

CREATE TABLE IF NOT EXISTS intervention_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    teacher_id UUID REFERENCES users(id) ON DELETE SET NULL,
    target_year_group INT CHECK (target_year_group BETWEEN 1 AND 6),
    sub_skill_keys TEXT[] DEFAULT '{}',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (school_id, name)
);

CREATE TABLE IF NOT EXISTS intervention_group_members (
    group_id UUID NOT NULL REFERENCES intervention_groups(id) ON DELETE CASCADE,
    pupil_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (group_id, pupil_id)
);

CREATE TABLE IF NOT EXISTS parent_digest_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pupil_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sent_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    summary TEXT NOT NULL
);

-- Year 1 modules
INSERT INTO curriculum_modules (id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage) VALUES
('c0000000-0000-0000-0000-000000000101', 'place_value', 'place_value.number_bonds_10', 1, 'Number Bonds to 10', 'Represent and use number bonds within 10', 'concrete'),
('c0000000-0000-0000-0000-000000000102', 'place_value', 'place_value.counting_to_20', 1, 'Counting to 20', 'Count to and across 20, forwards and backwards', 'concrete'),
('c0000000-0000-0000-0000-000000000103', 'geometry', 'geometry.clock_oclock', 1, 'O''clock and Half Past', 'Tell the time to the hour and half past', 'concrete')
ON CONFLICT (sub_skill_key) DO NOTHING;

-- Year 2 additions
INSERT INTO curriculum_modules (id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage) VALUES
('c0000000-0000-0000-0000-000000000201', 'place_value', 'place_value.two_digit', 2, 'Two-digit Place Value', 'Recognise the place value of each digit in a two-digit number', 'concrete'),
('c0000000-0000-0000-0000-000000000202', 'arithmetic', 'arithmetic.add_sub_20', 2, 'Add and Subtract to 20', 'Add and subtract one- and two-digit numbers to 20', 'pictorial'),
('c0000000-0000-0000-0000-000000000203', 'geometry', 'geometry.clock_quarter', 2, 'Quarter Past and To', 'Tell and write the time to quarter past and to', 'concrete')
ON CONFLICT (sub_skill_key) DO NOTHING;

-- Year 4–6 additions
INSERT INTO curriculum_modules (id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage) VALUES
('c0000000-0000-0000-0000-000000000401', 'place_value', 'place_value.negative_numbers', 5, 'Negative Numbers', 'Use negative numbers in context and on a number line', 'pictorial'),
('c0000000-0000-0000-0000-000000000402', 'fractions', 'fractions.decimals', 5, 'Decimal Place Value', 'Read, write, order and compare decimals up to 3 decimal places', 'concrete'),
('c0000000-0000-0000-0000-000000000403', 'fractions', 'fractions.percentages', 5, 'Percentages', 'Recognise the percent symbol and write percentages as fractions', 'pictorial'),
('c0000000-0000-0000-0000-000000000501', 'arithmetic', 'arithmetic.long_division', 5, 'Long Division', 'Divide numbers up to 4 digits by a two-digit number', 'abstract'),
('c0000000-0000-0000-0000-000000000601', 'arithmetic', 'arithmetic.ratio', 6, 'Ratio and Proportion', 'Solve problems involving ratio and proportion', 'abstract'),
('c0000000-0000-0000-0000-000000000602', 'assessment', 'assessment.explain_mistake', 6, 'Explain the Mistake', 'Explain reasoning and identify errors in worked examples', 'abstract'),
('c0000000-0000-0000-0000-000000000603', 'geometry', 'geometry.coordinates', 6, 'Coordinates', 'Describe positions on the full coordinate grid', 'pictorial')
ON CONFLICT (sub_skill_key) DO NOTHING;

-- Seed questions (one per new module for ui_component discovery)
INSERT INTO interactive_questions (id, module_id, difficulty_rating, question_data, correct_answer_payload, scaffolding_hints) VALUES
('d0000000-0000-0000-0000-000000000101', 'c0000000-0000-0000-0000-000000000101', 1,
 '{"ui_component":"NumberBonds","prompt":"What pairs with 7 to make 10?","config":{"target":10,"given":7}}',
 '{"partners":[3]}', '[]'),
('d0000000-0000-0000-0000-000000000102', 'c0000000-0000-0000-0000-000000000102', 1,
 '{"ui_component":"Base10Blocks","prompt":"Build the number 14.","config":{"target":14}}',
 '{"target":14,"tens":1,"ones":4}', '[]'),
('d0000000-0000-0000-0000-000000000103', 'c0000000-0000-0000-0000-000000000103', 1,
 '{"ui_component":"AnalogClock","prompt":"Set the clock to 3 o''clock.","config":{"type":"oclock","hour":3,"minute":0,"snapMinutes":60}}',
 '{"hour":3,"minute":0}', '[]'),
('d0000000-0000-0000-0000-000000000201', 'c0000000-0000-0000-0000-000000000201', 1,
 '{"ui_component":"Base10Blocks","prompt":"Build 47.","config":{"target":47}}',
 '{"target":47,"tens":4,"ones":7}', '[]'),
('d0000000-0000-0000-0000-000000000202', 'c0000000-0000-0000-0000-000000000202', 2,
 '{"ui_component":"NumberBonds","prompt":"What is 8 + 5?","config":{"target":13,"given":8,"mode":"sum"}}',
 '{"answer":13}', '[]'),
('d0000000-0000-0000-0000-000000000203', 'c0000000-0000-0000-0000-000000000203', 2,
 '{"ui_component":"AnalogClock","prompt":"Set quarter past 5.","config":{"type":"quarter_past","hour":5,"minute":15,"snapMinutes":15}}',
 '{"hour":5,"minute":15}', '[]'),
('d0000000-0000-0000-0000-000000000401', 'c0000000-0000-0000-0000-000000000401', 3,
 '{"ui_component":"NumberLineEstimator","prompt":"Place -3 on the number line.","config":{"min":-10,"max":10,"target":-3}}',
 '{"target":-3}', '[]'),
('d0000000-0000-0000-0000-000000000402', 'c0000000-0000-0000-0000-000000000402', 3,
 '{"ui_component":"Base10Blocks","prompt":"Build 3.45 using decimal blocks.","config":{"target":3.45,"decimal":true}}',
 '{"target":3.45,"ones":3,"tenths":4,"hundredths":5}', '[]'),
('d0000000-0000-0000-0000-000000000403', 'c0000000-0000-0000-0000-000000000403', 3,
 '{"ui_component":"RatioModule","prompt":"What is 50% of 80?","config":{"mode":"percentage","value":80,"percent":50}}',
 '{"answer":40}', '[]'),
('d0000000-0000-0000-0000-000000000501', 'c0000000-0000-0000-0000-000000000501', 3,
 '{"ui_component":"LongDivision","prompt":"Calculate 156 ÷ 12","config":{"dividend":156,"divisor":12}}',
 '{"quotient":[1,3],"remainder":0}', '[]'),
('d0000000-0000-0000-0000-000000000601', 'c0000000-0000-0000-0000-000000000601', 3,
 '{"ui_component":"RatioModule","prompt":"Share 24 in the ratio 2:1","config":{"mode":"ratio","total":24,"parts":[2,1]}}',
 '{"shares":[16,8]}', '[]'),
('d0000000-0000-0000-0000-000000000602', 'c0000000-0000-0000-0000-000000000602', 3,
 '{"ui_component":"ExplainMistake","prompt":"Zara wrote 4.5 × 10 = 4.50. Explain the mistake.","config":{"worked":"4.5 × 10 = 4.50","correctAnswer":"45","keywords":["digits move","place value","ten times"]}}',
 '{"keywords":["digits move","place value"]}', '[]'),
('d0000000-0000-0000-0000-000000000603', 'c0000000-0000-0000-0000-000000000603', 3,
 '{"ui_component":"NumberLineEstimator","prompt":"Plot point (3, 4) on the grid.","config":{"mode":"coordinates","x":3,"y":4}}',
 '{"x":3,"y":4}', '[]')
ON CONFLICT DO NOTHING;

-- Sample assessments for Maple Grove demo school
INSERT INTO assessments (id, school_id, title, type, year_group, question_ids, time_limit_minutes, available_from, available_until, created_by) VALUES
('e0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001',
 'Fractions End-of-Unit Check', 'end_of_unit', 4,
 ARRAY['d0000000-0000-0000-0000-000000000003'::uuid, 'd0000000-0000-0000-0000-000000000013'::uuid],
 25, NOW(), NOW() + INTERVAL '90 days', 'b0000000-0000-0000-0000-000000000001'),
('e0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000001',
 'Autumn Term Summative', 'summative_term', 4,
 ARRAY['d0000000-0000-0000-0000-000000000005'::uuid, 'd0000000-0000-0000-0000-000000000009'::uuid, 'd0000000-0000-0000-0000-000000000010'::uuid],
 45, NOW(), NOW() + INTERVAL '90 days', 'b0000000-0000-0000-0000-000000000001'),
('e0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000001',
 'Year 6 SATs Practice', 'sats_practice', 6,
 ARRAY['d0000000-0000-0000-0000-000000000008'::uuid, 'd0000000-0000-0000-0000-000000000602'::uuid, 'd0000000-0000-0000-0000-000000000601'::uuid],
 60, NOW(), NOW() + INTERVAL '120 days', 'b0000000-0000-0000-0000-000000000001')
ON CONFLICT DO NOTHING;
