CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    role varchar(20) NOT NULL,
    display_name varchar(120) NOT NULL,
    email varchar(254),
    password_hash text,
    google_subject varchar(255),
    student_code varchar(40),
    pin_hash text,
    status varchar(20) NOT NULL DEFAULT 'ACTIVE',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT accounts_role_check CHECK (role IN ('TEACHER', 'STUDENT')),
    CONSTRAINT accounts_status_check CHECK (status IN ('ACTIVE', 'DISABLED')),
    CONSTRAINT accounts_display_name_not_blank CHECK (btrim(display_name) <> ''),
    CONSTRAINT accounts_role_fields_check CHECK (
        (role = 'TEACHER' AND email IS NOT NULL AND btrim(email) <> ''
            AND (password_hash IS NOT NULL OR google_subject IS NOT NULL)
            AND student_code IS NULL AND pin_hash IS NULL)
        OR
        (role = 'STUDENT' AND student_code IS NOT NULL AND btrim(student_code) <> '' AND pin_hash IS NOT NULL
            AND password_hash IS NULL AND google_subject IS NULL)
    ),
    CONSTRAINT accounts_google_subject_not_blank CHECK (google_subject IS NULL OR btrim(google_subject) <> ''),
    CONSTRAINT accounts_student_code_normalized CHECK (student_code IS NULL OR (student_code = upper(student_code) AND btrim(student_code) <> ''))
);

CREATE UNIQUE INDEX accounts_email_lower_key ON accounts (lower(email)) WHERE email IS NOT NULL;
CREATE UNIQUE INDEX accounts_google_subject_key ON accounts (google_subject) WHERE google_subject IS NOT NULL;
CREATE UNIQUE INDEX accounts_student_code_key ON accounts (student_code) WHERE student_code IS NOT NULL;
CREATE INDEX accounts_role_status_idx ON accounts (role, status);

CREATE TABLE learning_spaces (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    teacher_account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE RESTRICT,
    name varchar(160) NOT NULL,
    description text,
    status varchar(20) NOT NULL DEFAULT 'ACTIVE',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT learning_spaces_name_not_blank CHECK (btrim(name) <> ''),
    CONSTRAINT learning_spaces_status_check CHECK (status IN ('ACTIVE', 'ARCHIVED'))
);
CREATE INDEX learning_spaces_teacher_status_idx ON learning_spaces (teacher_account_id, status);

CREATE TABLE space_join_codes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    learning_space_id uuid NOT NULL REFERENCES learning_spaces (id) ON DELETE RESTRICT,
    code_hash varchar(64) NOT NULL,
    expires_at timestamptz,
    max_uses integer,
    usage_count integer NOT NULL DEFAULT 0,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT space_join_codes_hash_len CHECK (char_length(code_hash) = 64),
    CONSTRAINT space_join_codes_max_uses_check CHECK (max_uses IS NULL OR max_uses > 0),
    CONSTRAINT space_join_codes_usage_check CHECK (usage_count >= 0 AND (max_uses IS NULL OR usage_count <= max_uses))
);
CREATE UNIQUE INDEX space_join_codes_hash_key ON space_join_codes (code_hash);
CREATE INDEX space_join_codes_space_created_idx ON space_join_codes (learning_space_id, created_at DESC);

CREATE TABLE enrollments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    learning_space_id uuid NOT NULL REFERENCES learning_spaces (id) ON DELETE RESTRICT,
    student_account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE RESTRICT,
    join_code_id uuid NOT NULL REFERENCES space_join_codes (id) ON DELETE RESTRICT,
    status varchar(20) NOT NULL DEFAULT 'ACTIVE',
    joined_at timestamptz NOT NULL DEFAULT now(),
    ended_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT enrollments_status_check CHECK (status IN ('ACTIVE', 'LEFT', 'REMOVED')),
    CONSTRAINT enrollments_ended_at_check CHECK (
        (status = 'ACTIVE' AND ended_at IS NULL)
        OR (status IN ('LEFT', 'REMOVED') AND ended_at IS NOT NULL)
    ),
    CONSTRAINT enrollments_joined_before_ended_check CHECK (ended_at IS NULL OR ended_at >= joined_at)
);
CREATE UNIQUE INDEX enrollments_active_unique ON enrollments (learning_space_id, student_account_id) WHERE status = 'ACTIVE';
CREATE INDEX enrollments_student_status_idx ON enrollments (student_account_id, status);
CREATE INDEX enrollments_join_code_idx ON enrollments (join_code_id);

CREATE TABLE consent_records (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    learner_account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE RESTRICT,
    consent_type varchar(80) NOT NULL,
    policy_version varchar(40) NOT NULL,
    consenting_person_name varchar(160) NOT NULL,
    consenting_person_relationship varchar(80) NOT NULL,
    consent_method varchar(40) NOT NULL,
    evidence_reference varchar(255),
    granted_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT consent_records_consent_fields_not_blank CHECK (
        btrim(consent_type) <> '' AND btrim(policy_version) <> ''
        AND btrim(consenting_person_name) <> '' AND btrim(consenting_person_relationship) <> ''
        AND btrim(consent_method) <> ''
    ),
    CONSTRAINT consent_records_revoked_check CHECK (revoked_at IS NULL OR revoked_at >= granted_at)
);
CREATE INDEX consent_records_learner_granted_idx ON consent_records (learner_account_id, granted_at DESC);

CREATE OR REPLACE FUNCTION validate_learning_space_owner() RETURNS trigger AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM accounts WHERE id = NEW.teacher_account_id AND role = 'TEACHER') THEN
        RAISE EXCEPTION 'learning space owner must be a TEACHER account';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER learning_space_owner_role_check
BEFORE INSERT OR UPDATE OF teacher_account_id ON learning_spaces
FOR EACH ROW EXECUTE FUNCTION validate_learning_space_owner();

CREATE OR REPLACE FUNCTION validate_enrollment_consistency() RETURNS trigger AS $$
DECLARE
    code_space uuid;
BEGIN
    IF NOT EXISTS (SELECT 1 FROM accounts WHERE id = NEW.student_account_id AND role = 'STUDENT') THEN
        RAISE EXCEPTION 'enrollment student must be a STUDENT account';
    END IF;
    SELECT learning_space_id INTO code_space FROM space_join_codes WHERE id = NEW.join_code_id;
    IF code_space IS NULL OR code_space <> NEW.learning_space_id THEN
        RAISE EXCEPTION 'join code must belong to the enrollment learning space';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER enrollment_consistency_check
BEFORE INSERT OR UPDATE OF learning_space_id, student_account_id, join_code_id ON enrollments
FOR EACH ROW EXECUTE FUNCTION validate_enrollment_consistency();

CREATE OR REPLACE FUNCTION validate_consent_learner() RETURNS trigger AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM accounts WHERE id = NEW.learner_account_id AND role = 'STUDENT') THEN
        RAISE EXCEPTION 'consent learner must be a STUDENT account';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER consent_learner_role_check
BEFORE INSERT OR UPDATE OF learner_account_id ON consent_records
FOR EACH ROW EXECUTE FUNCTION validate_consent_learner();
