-- MTC session results for times-tables diagnostic tracking

CREATE TABLE mtc_assessments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pupil_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    practice_session_id UUID REFERENCES practice_sessions(id) ON DELETE SET NULL,
    year_group INT NOT NULL CHECK (year_group BETWEEN 1 AND 6),
    questions_total INT NOT NULL,
    questions_correct INT NOT NULL,
    completed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE mtc_fact_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id UUID NOT NULL REFERENCES mtc_assessments(id) ON DELETE CASCADE,
    factor_a INT NOT NULL CHECK (factor_a BETWEEN 2 AND 12),
    factor_b INT NOT NULL CHECK (factor_b BETWEEN 2 AND 12),
    is_correct BOOLEAN NOT NULL,
    response_time_ms INT,
    UNIQUE (assessment_id, factor_a, factor_b)
);

CREATE INDEX idx_mtc_assessments_pupil ON mtc_assessments(pupil_id, completed_at DESC);
CREATE INDEX idx_mtc_fact_results_assessment ON mtc_fact_results(assessment_id);
