CREATE TABLE classrooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    name VARCHAR(50) NOT NULL,
    year_group INT CHECK (year_group BETWEEN 1 AND 6),
    teacher_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (school_id, name)
);

-- Seed classrooms from existing pupil class names
INSERT INTO classrooms (school_id, name, year_group)
SELECT u.school_id, u.class_name, MIN(u.year_group)
FROM users u
WHERE u.role = 'pupil' AND u.class_name IS NOT NULL AND u.class_name <> ''
GROUP BY u.school_id, u.class_name
ON CONFLICT (school_id, name) DO NOTHING;

-- Link teachers to their classrooms
UPDATE classrooms c
SET teacher_id = t.id
FROM users t
WHERE t.school_id = c.school_id
  AND t.role IN ('teacher', 'senco')
  AND t.class_name = c.name
  AND c.teacher_id IS NULL;
