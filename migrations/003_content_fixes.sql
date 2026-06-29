-- Fix pictogram wording (remove "children" as counting unit)
UPDATE interactive_questions
SET question_data = jsonb_set(
  jsonb_set(
    question_data,
    '{prompt}',
    '"Build a pictogram. Each star = 2 votes."'
  ),
  '{config,unit}',
  '"votes"'
)
WHERE question_data->>'ui_component' = 'PictogramBuilder';

UPDATE interactive_questions
SET question_data = jsonb_set(
  question_data,
  '{prompt}',
  '"Use the fraction wall to find fractions equal to 1/2."'
)
WHERE question_data->>'ui_component' = 'FractionWall';

UPDATE interactive_questions
SET correct_answer_payload = '{"counts":{"Dogs":3,"Cats":2,"Fish":1},"scale":2,"data":{"Dogs":6,"Cats":4,"Fish":2}}'::jsonb
WHERE question_data->>'ui_component' = 'PictogramBuilder';
