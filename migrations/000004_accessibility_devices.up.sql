CREATE TABLE learner_accessibility_settings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    learner_account_id uuid NOT NULL UNIQUE REFERENCES accounts (id) ON DELETE RESTRICT,
    dwell_time_ms integer,
    target_size integer,
    feedback_mode varchar(40),
    audio_enabled boolean NOT NULL DEFAULT true,
    tts_enabled boolean NOT NULL DEFAULT false,
    cursor_enabled boolean NOT NULL DEFAULT true,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT learner_accessibility_dwell_check CHECK (dwell_time_ms IS NULL OR dwell_time_ms > 0),
    CONSTRAINT learner_accessibility_target_check CHECK (target_size IS NULL OR target_size > 0)
);

CREATE TABLE devices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    installation_id varchar(128) NOT NULL UNIQUE,
    device_model varchar(160),
    android_version varchar(80),
    app_version varchar(80),
    last_seen_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    CONSTRAINT devices_installation_not_blank CHECK (btrim(installation_id) <> '')
);

CREATE TABLE calibration_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    learner_account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE RESTRICT,
    device_id uuid NOT NULL REFERENCES devices (id) ON DELETE RESTRICT,
    performed_by_account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE RESTRICT,
    result_status varchar(40) NOT NULL,
    sdk_version varchar(80),
    result_metrics jsonb NOT NULL DEFAULT '{}'::jsonb,
    settings_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb,
    performed_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT calibration_result_status_not_blank CHECK (btrim(result_status) <> ''),
    CONSTRAINT calibration_result_object CHECK (jsonb_typeof(result_metrics) = 'object'),
    CONSTRAINT calibration_settings_object CHECK (jsonb_typeof(settings_snapshot) = 'object')
);
CREATE INDEX calibration_sessions_learner_performed_idx ON calibration_sessions (learner_account_id, performed_at DESC);
CREATE INDEX calibration_sessions_device_performed_idx ON calibration_sessions (device_id, performed_at DESC);
CREATE INDEX calibration_sessions_performed_by_idx ON calibration_sessions (performed_by_account_id);

CREATE TABLE auth_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    family_id uuid NOT NULL,
    account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE RESTRICT,
    device_id uuid REFERENCES devices (id) ON DELETE RESTRICT,
    device_label varchar(120),
    refresh_token_hash varchar(64) NOT NULL,
    expires_at timestamptz NOT NULL,
    last_used_at timestamptz,
    revoked_at timestamptz,
    replaced_by_session_id uuid REFERENCES auth_sessions (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT auth_sessions_refresh_token_hash_key UNIQUE (refresh_token_hash),
    CONSTRAINT auth_sessions_refresh_token_hash_len CHECK (char_length(refresh_token_hash) = 64)
);

CREATE INDEX learner_accessibility_settings_updated_idx ON learner_accessibility_settings (updated_at DESC);
CREATE INDEX devices_last_seen_idx ON devices (last_seen_at DESC);
CREATE INDEX auth_sessions_account_expires_idx ON auth_sessions (account_id, expires_at);
CREATE INDEX auth_sessions_family_idx ON auth_sessions (family_id);
CREATE INDEX auth_sessions_device_idx ON auth_sessions (device_id);

CREATE OR REPLACE FUNCTION validate_student_account(account_id uuid) RETURNS boolean AS $$
BEGIN
    RETURN EXISTS (SELECT 1 FROM accounts WHERE id = account_id AND role = 'STUDENT');
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION validate_learner_accessibility_account() RETURNS trigger AS $$
BEGIN
    IF NOT validate_student_account(NEW.learner_account_id) THEN
        RAISE EXCEPTION 'learner accessibility settings must belong to a STUDENT account';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER learner_accessibility_account_role_check
BEFORE INSERT OR UPDATE OF learner_account_id ON learner_accessibility_settings
FOR EACH ROW EXECUTE FUNCTION validate_learner_accessibility_account();

CREATE OR REPLACE FUNCTION validate_calibration_accounts() RETURNS trigger AS $$
BEGIN
    IF NOT validate_student_account(NEW.learner_account_id) THEN
        RAISE EXCEPTION 'calibration learner must be a STUDENT account';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM accounts WHERE id = NEW.performed_by_account_id) THEN
        RAISE EXCEPTION 'calibration performer must reference an account';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
CREATE TRIGGER calibration_account_role_check
BEFORE INSERT OR UPDATE OF learner_account_id, performed_by_account_id ON calibration_sessions
FOR EACH ROW EXECUTE FUNCTION validate_calibration_accounts();
