-- Seed fictional demo schools (open source — no real school names)
INSERT INTO schools (id, name, slug, urn, local_authority) VALUES
('a0000000-0000-0000-0000-000000000001', 'Maple Grove Demo School', 'maple-grove-demo', 'DEMO0001', 'Demo Borough'),
('a0000000-0000-0000-0000-000000000002', 'Cedar Hill Demo School', 'cedar-hill-demo', 'DEMO0002', 'Demo Borough');

-- bcrypt hashes for demo accounts
INSERT INTO users (id, school_id, role, username, pin_hash, password_hash, year_group, class_name, display_name) VALUES
('b0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', 'teacher', 'jsmith', NULL, '$2a$12$EoGQP3.bWubc4MPOwrQtduPzy4c9piKGpXl3Yv/kNcWsQ.We1iO.a', NULL, 'Butterflies', 'Mrs Smith'),
('b0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000001', 'pupil', 'alex.j', '$2a$12$5MDC7hz/IL7Z9yL3IOCiguysBiZm9BBmVw/CiAaBAZGNDyt3Rg4Aa', NULL, 4, 'Butterflies', 'Alex Johnson'),
('b0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000001', 'pupil', 'mia.p', '$2a$12$5MDC7hz/IL7Z9yL3IOCiguysBiZm9BBmVw/CiAaBAZGNDyt3Rg4Aa', NULL, 4, 'Butterflies', 'Mia Patel'),
('b0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000001', 'pupil', 'sam.w', '$2a$12$5MDC7hz/IL7Z9yL3IOCiguysBiZm9BBmVw/CiAaBAZGNDyt3Rg4Aa', NULL, 3, 'Butterflies', 'Sam Williams'),
('b0000000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000001', 'senco', 'r.brown', NULL, '$2a$12$EoGQP3.bWubc4MPOwrQtduPzy4c9piKGpXl3Yv/kNcWsQ.We1iO.a', NULL, NULL, 'Mrs Brown'),
('b0000000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000001', 'it_admin', 'admin', NULL, '$2a$12$EoGQP3.bWubc4MPOwrQtduPzy4c9piKGpXl3Yv/kNcWsQ.We1iO.a', NULL, NULL, 'IT Admin');

INSERT INTO users (id, school_id, role, username, pin_hash, password_hash, year_group, class_name, display_name) VALUES
('b0000000-0000-0000-0000-000000000101', 'a0000000-0000-0000-0000-000000000002', 'teacher', 't.jones', NULL, '$2a$12$EoGQP3.bWubc4MPOwrQtduPzy4c9piKGpXl3Yv/kNcWsQ.We1iO.a', NULL, 'Oak', 'Mr Jones'),
('b0000000-0000-0000-0000-000000000102', 'a0000000-0000-0000-0000-000000000002', 'pupil', 'emma.k', '$2a$12$5MDC7hz/IL7Z9yL3IOCiguysBiZm9BBmVw/CiAaBAZGNDyt3Rg4Aa', NULL, 4, 'Oak', 'Emma King'),
('b0000000-0000-0000-0000-000000000103', 'a0000000-0000-0000-0000-000000000002', 'it_admin', 'cedar.admin', NULL, '$2a$12$EoGQP3.bWubc4MPOwrQtduPzy4c9piKGpXl3Yv/kNcWsQ.We1iO.a', NULL, NULL, 'Cedar Hill IT Admin');

-- Curriculum modules
INSERT INTO curriculum_modules (id, strand, sub_skill_key, year_group, title, nc_objective, cpa_stage) VALUES
('c0000000-0000-0000-0000-000000000001', 'place_value', 'place_value.three_digit', 3, 'Three-digit Place Value', 'Recognise the place value of each digit in a three-digit number', 'concrete'),
('c0000000-0000-0000-0000-000000000002', 'fractions', 'fractions.equivalent_fractions', 3, 'Equivalent Fractions', 'Recognise and show equivalent fractions', 'pictorial'),
('c0000000-0000-0000-0000-000000000003', 'place_value', 'place_value.estimate_number_line', 3, 'Number Line Estimation', 'Identify, represent and estimate numbers using different representations', 'pictorial'),
('c0000000-0000-0000-0000-000000000004', 'arithmetic', 'arithmetic.column_addition', 4, 'Column Addition', 'Add numbers with up to 4 digits using formal written methods', 'abstract'),
('c0000000-0000-0000-0000-000000000005', 'arithmetic', 'arithmetic.long_multiplication', 5, 'Long Multiplication', 'Multiply up to 4 digits by a two-digit number', 'abstract'),
('c0000000-0000-0000-0000-000000000006', 'arithmetic', 'arithmetic.bodmas', 6, 'Order of Operations', 'Use knowledge of order of operations', 'abstract'),
('c0000000-0000-0000-0000-000000000007', 'arithmetic', 'arithmetic.times_tables', 4, 'Times Tables', 'Recall multiplication facts up to 12 x 12', 'abstract'),
('c0000000-0000-0000-0000-000000000008', 'geometry', 'geometry.analogue_clock', 3, 'Analogue Clock', 'Tell and write the time from an analogue clock', 'concrete'),
('c0000000-0000-0000-0000-000000000009', 'geometry', 'geometry.shape_classification', 4, 'Shape Classification', 'Compare and classify geometric shapes', 'pictorial'),
('c0000000-0000-0000-0000-000000000010', 'geometry', 'geometry.perimeter_area', 4, 'Perimeter and Area', 'Measure and calculate perimeter and area', 'concrete'),
('c0000000-0000-0000-0000-000000000011', 'statistics', 'statistics.bar_charts', 3, 'Bar Charts', 'Interpret and present data using bar charts', 'pictorial'),
('c0000000-0000-0000-0000-000000000012', 'statistics', 'statistics.pictograms', 2, 'Pictograms', 'Interpret and construct pictograms', 'pictorial'),
('c0000000-0000-0000-0000-000000000013', 'fractions', 'fractions.visualise', 2, 'Fraction Visualiser', 'Recognise, find and write fractions', 'concrete');

-- Interactive questions
INSERT INTO interactive_questions (id, module_id, difficulty_rating, question_data, correct_answer_payload, scaffolding_hints) VALUES
-- Base 10
('d0000000-0000-0000-0000-000000000001', 'c0000000-0000-0000-0000-000000000001', 2,
 '{"ui_component":"Base10Blocks","prompt":"Build the number 347 using Base 10 blocks.","config":{"target":347,"columns":["hundreds","tens","ones"],"showThousands":false}}',
 '{"target":347,"hundreds":3,"tens":4,"ones":7}',
 '["How many hundreds are in 347? Look at the first digit.","The hundreds are done for you — now complete tens and ones."]'),

('d0000000-0000-0000-0000-000000000002', 'c0000000-0000-0000-0000-000000000001', 4,
 '{"ui_component":"Base10Blocks","prompt":"Build the number 304. Watch out for the zero tens!","config":{"target":304,"columns":["hundreds","tens","ones"]}}',
 '{"target":304,"hundreds":3,"tens":0,"ones":4}',
 '["A zero in the tens place means no rods in that column."]'),

-- Fraction Wall
('d0000000-0000-0000-0000-000000000003', 'c0000000-0000-0000-0000-000000000002', 2,
 '{"ui_component":"FractionWall","prompt":"Use the fraction wall to find fractions equal to 1/2.","config":{"targetFraction":0.5,"maxDenominator":12}}',
 '{"target":0.5,"valid_segments":[0.5,0.25,0.25],"require_multi_row":true}',
 '["Look at different rows — equivalent fractions can be different sizes."]'),

-- Number Line
('d0000000-0000-0000-0000-000000000004', 'c0000000-0000-0000-0000-000000000003', 3,
 '{"ui_component":"NumberLineEstimator","prompt":"Place 450 on the number line.","config":{"min":0,"max":1000,"target":450,"showTicks":false}}',
 '{"target":450}',
 '["450 is just less than halfway between 0 and 1000."]'),

-- Column Method
('d0000000-0000-0000-0000-000000000005', 'c0000000-0000-0000-0000-000000000004', 2,
 '{"ui_component":"ColumnMethod","prompt":"Work out 345 + 178","config":{"operation":"add","operands":[345,178],"columns":3}}',
 '{"answer":[5,2,4],"carry":[1,1,0]}',
 '["Start from the Ones column on the right."]'),

('d0000000-0000-0000-0000-000000000006', 'c0000000-0000-0000-0000-000000000004', 3,
 '{"ui_component":"ColumnMethod","prompt":"Work out 502 - 167","config":{"operation":"subtract","operands":[502,167],"columns":3}}',
 '{"answer":[5,3,3],"carry":[]}',
 '["You may need to exchange from the tens column."]'),

-- Long Multiplication
('d0000000-0000-0000-0000-000000000007', 'c0000000-0000-0000-0000-000000000005', 3,
 '{"ui_component":"LongMultiplication","prompt":"Calculate 345 x 27","config":{"multiplicand":345,"multiplier":27}}',
 '{"partial1":[5,3,1,2],"partial2":[0,0,9,6],"final":[5,3,1,5]}',
 '["Remember the placeholder zero in the second partial product."]'),

-- BODMAS
('d0000000-0000-0000-0000-000000000008', 'c0000000-0000-0000-0000-000000000006', 3,
 '{"ui_component":"BODMASSequencer","prompt":"Solve step by step: 5 x (3 + 4) - 8 / 2","config":{"equation":"5 × (3 + 4) − 8 ÷ 2","steps":["(3 + 4)","5 × 7","35 − 8 ÷ 2","8 ÷ 2","35 − 4","31"]}}',
 '{"steps":[7,35,4,4,31,31]}',
 '["Brackets come first in BODMAS!"]'),

-- Times Tables
('d0000000-0000-0000-0000-000000000009', 'c0000000-0000-0000-0000-000000000007', 2,
 '{"ui_component":"TimesTables","prompt":"What is 6 x 7?","config":{"table":6,"multiplier":7,"timeLimit":6}}',
 '{"answer":42}',
 '["Try counting in sixes seven times."]'),

('d0000000-0000-0000-0000-000000000010', 'c0000000-0000-0000-0000-000000000007', 2,
 '{"ui_component":"TimesTables","prompt":"What is 8 x 9?","config":{"table":8,"multiplier":9,"timeLimit":6}}',
 '{"answer":72}',
 '["8 x 10 = 80, so 8 x 9 is one less."]'),

-- Analog Clock
('d0000000-0000-0000-0000-000000000011', 'c0000000-0000-0000-0000-000000000008', 2,
 '{"ui_component":"AnalogClock","prompt":"Set the clock to quarter past 4.","config":{"type":"quarter_past","snapMinutes":5}}',
 '{"hour":4,"minute":15}',
 '["Quarter past means 15 minutes past the hour."]'),

('d0000000-0000-0000-0000-000000000012', 'c0000000-0000-0000-0000-000000000008', 4,
 '{"ui_component":"AnalogClock","prompt":"Set the clock to 08:47","config":{"type":"any_minute","snapMinutes":1}}',
 '{"hour":8,"minute":47}',
 '["The minute hand points just before 9 for 47 minutes."]'),

-- Shape Matrix
('d0000000-0000-0000-0000-000000000013', 'c0000000-0000-0000-0000-000000000009', 3,
 '{"ui_component":"ShapeMatrix","prompt":"Sort the shapes into the Carroll diagram.","config":{"mode":"carroll","shapes":["square","rhombus","right-angled triangle","equilateral triangle"]}}',
 '{"placements":{"square":"quad_yes_right_yes","rhombus":"quad_yes_right_no","right-angled triangle":"quad_no_right_yes","equilateral triangle":"quad_no_right_no"}}',
 '["Read both labels for each cell before placing a shape."]'),

-- Perimeter Area
('d0000000-0000-0000-0000-000000000014', 'c0000000-0000-0000-0000-000000000010', 2,
 '{"ui_component":"PerimeterAreaGrid","prompt":"Count the area of this shape in cm².","config":{"mode":"area","shape":"rectangle","width":4,"height":3}}',
 '{"mode":"count","count":12,"answer":12}',
 '["Click each square inside the shape to count them."]'),

-- Live Graph
('d0000000-0000-0000-0000-000000000015', 'c0000000-0000-0000-0000-000000000011', 3,
 '{"ui_component":"LiveGraphBuilder","prompt":"Build a bar chart from the data table.","config":{"categories":["Apple","Banana","Orange","Strawberry"],"data":{"Apple":8,"Banana":5,"Orange":6,"Strawberry":5},"maxY":10}}',
 '{"heights":{"Apple":8,"Banana":5,"Orange":6,"Strawberry":5},"answers":{"more_apple_banana":3,"total":24,"fewest":"Banana"}}',
 '["Match each bar height to the number in the table."]'),

-- Pictogram
('d0000000-0000-0000-0000-000000000016', 'c0000000-0000-0000-0000-000000000012', 2,
 '{"ui_component":"PictogramBuilder","prompt":"Build a pictogram. Each star = 2 votes.","config":{"scale":2,"unit":"votes","categories":["Dogs","Cats","Fish"],"data":{"Dogs":6,"Cats":4,"Fish":2}}}',
 '{"counts":{"Dogs":3,"Cats":2,"Fish":1},"scale":2,"data":{"Dogs":6,"Cats":4,"Fish":2}}',
 '["Divide each count by 2 to find how many stars to place."]'),

-- Fraction Visualiser
('d0000000-0000-0000-0000-000000000017', 'c0000000-0000-0000-0000-000000000013', 1,
 '{"ui_component":"FractionVisualizer","prompt":"Shade 3/4 of the shape.","config":{"denominator":4,"targetNumerator":3}}',
 '{"numerator":3,"denominator":4}',
 '["The bottom number tells you how many equal parts."]');

-- Additional questions for queue variety
INSERT INTO interactive_questions (id, module_id, difficulty_rating, question_data, correct_answer_payload, scaffolding_hints)
SELECT gen_random_uuid(), module_id, difficulty_rating, question_data, correct_answer_payload, scaffolding_hints
FROM interactive_questions
LIMIT 15;
