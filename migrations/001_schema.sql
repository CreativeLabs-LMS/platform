CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE schools (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(200) NOT NULL,
    slug VARCHAR(50) UNIQUE,
    urn VARCHAR(20) UNIQUE,
    local_authority VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id),
    role VARCHAR(20) NOT NULL
        CHECK (role IN ('pupil','teacher','senco','headteacher','it_admin')),
    username VARCHAR(100) NOT NULL,
    pin_hash VARCHAR(255),
    password_hash VARCHAR(255),
    year_group INT CHECK (year_group BETWEEN 1 AND 6),
    class_name VARCHAR(50),
    display_name VARCHAR(100) NOT NULL,
    send_flags JSONB DEFAULT '{}',
    failed_login_attempts INT DEFAULT 0,
    locked_until TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP,
    UNIQUE (school_id, username)
);

CREATE TABLE curriculum_modules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    strand VARCHAR(50) NOT NULL,
    sub_skill_key VARCHAR(100) UNIQUE NOT NULL,
    year_group INT NOT NULL CHECK (year_group BETWEEN 1 AND 6),
    title VARCHAR(150) NOT NULL,
    nc_objective TEXT,
    cpa_stage VARCHAR(20) CHECK (cpa_stage IN ('concrete','pictorial','abstract'))
);

CREATE TABLE interactive_questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    module_id UUID NOT NULL REFERENCES curriculum_modules(id) ON DELETE CASCADE,
    difficulty_rating INT NOT NULL CHECK (difficulty_rating BETWEEN 1 AND 5),
    question_data JSONB NOT NULL,
    correct_answer_payload JSONB NOT NULL,
    scaffolding_hints JSONB DEFAULT '[]',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE pupil_skill_ratings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pupil_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sub_skill_key VARCHAR(100) NOT NULL,
    ems NUMERIC(4,3) DEFAULT 0.0,
    next_review_at TIMESTAMP,
    total_attempts INT DEFAULT 0,
    correct_streak INT DEFAULT 0,
    consecutive_low_sessions INT DEFAULT 0,
    last_updated TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (pupil_id, sub_skill_key)
);

CREATE TABLE answer_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pupil_id UUID NOT NULL REFERENCES users(id),
    question_id UUID NOT NULL REFERENCES interactive_questions(id),
    session_id UUID NOT NULL,
    is_correct BOOLEAN NOT NULL,
    partial_credit NUMERIC(3,2) DEFAULT 1.0,
    response_time_ms INT NOT NULL,
    hints_used INT DEFAULT 0,
    pupil_answer JSONB,
    answered_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_answer_events_pupil ON answer_events(pupil_id, answered_at DESC);
CREATE INDEX idx_answer_events_session ON answer_events(session_id);
CREATE INDEX idx_skill_ratings_review ON pupil_skill_ratings(next_review_at)
    WHERE next_review_at IS NOT NULL;

CREATE TABLE assessments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id),
    title VARCHAR(200) NOT NULL,
    type VARCHAR(30) NOT NULL
        CHECK (type IN ('end_of_unit','summative_term','sats_practice','teacher_custom')),
    year_group INT NOT NULL,
    question_ids UUID[] NOT NULL,
    time_limit_minutes INT,
    available_from TIMESTAMP,
    available_until TIMESTAMP,
    created_by UUID REFERENCES users(id)
);

CREATE TABLE assessment_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id UUID NOT NULL REFERENCES assessments(id),
    pupil_id UUID NOT NULL REFERENCES users(id),
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    submitted_at TIMESTAMP,
    score_fluency NUMERIC(5,2),
    score_reasoning NUMERIC(5,2),
    score_problem_solving NUMERIC(5,2),
    answer_events UUID[]
);

CREATE TABLE teacher_alerts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pupil_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sub_skill_key VARCHAR(100) NOT NULL,
    message TEXT NOT NULL,
    acknowledged BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE pupil_badges (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pupil_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sub_skill_key VARCHAR(100) NOT NULL,
    earned_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (pupil_id, sub_skill_key)
);

CREATE TABLE practice_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pupil_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,
    questions_total INT DEFAULT 0,
    questions_correct INT DEFAULT 0
);
