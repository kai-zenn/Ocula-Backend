CREATE TABLE material_progress (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    enrollment_id uuid NOT NULL REFERENCES enrollments (id) ON DELETE RESTRICT,
    material_id uuid NOT NULL REFERENCES materials (id) ON DELETE RESTRICT,
    status varchar(20) NOT NULL DEFAULT 'IN_PROGRESS',
    first_opened_at timestamptz,
    last_accessed_at timestamptz,
    completed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT material_progress_status_check CHECK (status IN ('IN_PROGRESS', 'COMPLETED')),
    CONSTRAINT material_progress_completed_check CHECK (
        (status = 'COMPLETED' AND completed_at IS NOT NULL)
        OR (status = 'IN_PROGRESS' AND completed_at IS NULL)
    ),
    CONSTRAINT material_progress_access_check CHECK (
        first_opened_at IS NULL OR last_accessed_at IS NULL OR last_accessed_at >= first_opened_at
    ),
    CONSTRAINT material_progress_completion_access_check CHECK (
        completed_at IS NULL OR (first_opened_at IS NOT NULL AND completed_at >= first_opened_at)
    ),
    UNIQUE (enrollment_id, material_id)
);
CREATE INDEX material_progress_material_idx ON material_progress (material_id);

CREATE TABLE quiz_attempts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    enrollment_id uuid NOT NULL REFERENCES enrollments (id) ON DELETE RESTRICT,
    quiz_version_id uuid NOT NULL REFERENCES quiz_versions (id) ON DELETE RESTRICT,
    attempt_number integer NOT NULL,
    client_attempt_id varchar(128) NOT NULL,
    status varchar(20) NOT NULL DEFAULT 'IN_PROGRESS',
    score numeric(12,3),
    max_score numeric(12,3),
    started_at timestamptz NOT NULL DEFAULT now(),
    submitted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quiz_attempts_number_check CHECK (attempt_number > 0),
    CONSTRAINT quiz_attempts_status_check CHECK (status IN ('IN_PROGRESS', 'SUBMITTED', 'ABANDONED')),
    CONSTRAINT quiz_attempts_score_check CHECK (score IS NULL OR score >= 0),
    CONSTRAINT quiz_attempts_max_score_check CHECK (max_score IS NULL OR max_score >= 0),
    CONSTRAINT quiz_attempts_score_max_check CHECK (score IS NULL OR max_score IS NULL OR score <= max_score),
    CONSTRAINT quiz_attempts_submitted_check CHECK (
        (status = 'SUBMITTED' AND submitted_at IS NOT NULL AND score IS NOT NULL AND max_score IS NOT NULL)
        OR (status <> 'SUBMITTED' AND submitted_at IS NULL)
    ),
    UNIQUE (enrollment_id, quiz_version_id, attempt_number),
    UNIQUE (client_attempt_id),
    UNIQUE (id, quiz_version_id)
);
CREATE INDEX quiz_attempts_enrollment_status_idx ON quiz_attempts (enrollment_id, status);
CREATE INDEX quiz_attempts_quiz_version_idx ON quiz_attempts (quiz_version_id);

CREATE TABLE quiz_attempt_answers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    attempt_id uuid NOT NULL REFERENCES quiz_attempts (id) ON DELETE RESTRICT,
    question_id uuid NOT NULL REFERENCES quiz_questions (id) ON DELETE RESTRICT,
    selected_option_id uuid NOT NULL,
    is_correct boolean NOT NULL DEFAULT false,
    points_awarded numeric(12,3) NOT NULL DEFAULT 0,
    answered_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quiz_attempt_answers_points_check CHECK (points_awarded >= 0),
    CONSTRAINT quiz_attempt_answers_selected_option_fk FOREIGN KEY (selected_option_id, question_id)
        REFERENCES quiz_options (id, question_id) ON DELETE RESTRICT,
    UNIQUE (attempt_id, question_id)
);
CREATE INDEX quiz_attempt_answers_question_idx ON quiz_attempt_answers (question_id);
CREATE INDEX quiz_attempt_answers_option_idx ON quiz_attempt_answers (selected_option_id);

CREATE OR REPLACE FUNCTION validate_material_progress_space() RETURNS trigger AS $$
DECLARE
    enrollment_space uuid;
    material_space uuid;
BEGIN
    SELECT learning_space_id INTO enrollment_space FROM enrollments WHERE id = NEW.enrollment_id;
    SELECT s.learning_space_id INTO material_space
    FROM materials m JOIN topics t ON t.id = m.topic_id
    JOIN subjects s ON s.id = t.subject_id
    WHERE m.id = NEW.material_id;
    IF enrollment_space IS NULL OR material_space IS NULL OR enrollment_space <> material_space THEN
        RAISE EXCEPTION 'material and enrollment must belong to the same learning space';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER material_progress_space_check
BEFORE INSERT OR UPDATE OF enrollment_id, material_id ON material_progress
FOR EACH ROW EXECUTE FUNCTION validate_material_progress_space();

CREATE OR REPLACE FUNCTION validate_quiz_attempt_space() RETURNS trigger AS $$
DECLARE
    enrollment_space uuid;
    quiz_space uuid;
BEGIN
    SELECT learning_space_id INTO enrollment_space FROM enrollments WHERE id = NEW.enrollment_id;
    SELECT s.learning_space_id INTO quiz_space
    FROM quiz_versions v JOIN quizzes q ON q.id = v.quiz_id
    JOIN topics t ON t.id = q.topic_id
    JOIN subjects s ON s.id = t.subject_id
    WHERE v.id = NEW.quiz_version_id;
    IF enrollment_space IS NULL OR quiz_space IS NULL OR enrollment_space <> quiz_space THEN
        RAISE EXCEPTION 'quiz version and enrollment must belong to the same learning space';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER quiz_attempts_space_check
BEFORE INSERT OR UPDATE OF enrollment_id, quiz_version_id ON quiz_attempts
FOR EACH ROW EXECUTE FUNCTION validate_quiz_attempt_space();

CREATE OR REPLACE FUNCTION validate_quiz_answer_consistency() RETURNS trigger AS $$
DECLARE
    attempt_version uuid;
    question_version uuid;
BEGIN
    SELECT quiz_version_id INTO attempt_version FROM quiz_attempts WHERE id = NEW.attempt_id;
    SELECT quiz_version_id INTO question_version FROM quiz_questions WHERE id = NEW.question_id;
    IF attempt_version IS NULL OR question_version IS NULL OR attempt_version <> question_version THEN
        RAISE EXCEPTION 'answer question must belong to the attempted quiz version';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER quiz_answer_consistency_check
BEFORE INSERT OR UPDATE OF attempt_id, question_id ON quiz_attempt_answers
FOR EACH ROW EXECUTE FUNCTION validate_quiz_answer_consistency();
