CREATE TABLE subjects (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    learning_space_id uuid NOT NULL REFERENCES learning_spaces (id) ON DELETE RESTRICT,
    title varchar(160) NOT NULL,
    description text,
    position integer NOT NULL DEFAULT 0,
    status varchar(20) NOT NULL DEFAULT 'ACTIVE',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT subjects_title_not_blank CHECK (btrim(title) <> ''),
    CONSTRAINT subjects_position_check CHECK (position >= 0),
    CONSTRAINT subjects_status_check CHECK (status IN ('ACTIVE', 'ARCHIVED'))
);
CREATE INDEX subjects_space_status_position_idx ON subjects (learning_space_id, status, position);

CREATE TABLE topics (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    subject_id uuid NOT NULL REFERENCES subjects (id) ON DELETE RESTRICT,
    title varchar(160) NOT NULL,
    description text,
    position integer NOT NULL DEFAULT 0,
    status varchar(20) NOT NULL DEFAULT 'ACTIVE',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT topics_title_not_blank CHECK (btrim(title) <> ''),
    CONSTRAINT topics_position_check CHECK (position >= 0),
    CONSTRAINT topics_status_check CHECK (status IN ('ACTIVE', 'ARCHIVED'))
);
CREATE INDEX topics_subject_status_position_idx ON topics (subject_id, status, position);

CREATE TABLE materials (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    topic_id uuid NOT NULL REFERENCES topics (id) ON DELETE RESTRICT,
    title varchar(160) NOT NULL,
    description text,
    content_json jsonb NOT NULL DEFAULT '{}'::jsonb,
    position integer NOT NULL DEFAULT 0,
    publication_status varchar(20) NOT NULL DEFAULT 'DRAFT',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz,
    CONSTRAINT materials_title_not_blank CHECK (btrim(title) <> ''),
    CONSTRAINT materials_position_check CHECK (position >= 0),
    CONSTRAINT materials_content_object CHECK (jsonb_typeof(content_json) = 'object'),
    CONSTRAINT materials_status_check CHECK (publication_status IN ('DRAFT', 'PUBLISHED', 'ARCHIVED')),
    CONSTRAINT materials_published_check CHECK (
        (publication_status = 'PUBLISHED' AND published_at IS NOT NULL)
        OR (publication_status <> 'PUBLISHED' AND published_at IS NULL)
    )
);
CREATE INDEX materials_topic_status_position_idx ON materials (topic_id, publication_status, position);

CREATE TABLE quizzes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    topic_id uuid NOT NULL REFERENCES topics (id) ON DELETE RESTRICT,
    title varchar(160) NOT NULL,
    description text,
    status varchar(20) NOT NULL DEFAULT 'ACTIVE',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quizzes_title_not_blank CHECK (btrim(title) <> ''),
    CONSTRAINT quizzes_status_check CHECK (status IN ('ACTIVE', 'ARCHIVED'))
);
CREATE INDEX quizzes_topic_status_idx ON quizzes (topic_id, status);

CREATE TABLE quiz_versions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    quiz_id uuid NOT NULL REFERENCES quizzes (id) ON DELETE RESTRICT,
    version_number integer NOT NULL,
    instructions text,
    settings_json jsonb NOT NULL DEFAULT '{}'::jsonb,
    status varchar(20) NOT NULL DEFAULT 'DRAFT',
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz,
    CONSTRAINT quiz_versions_number_check CHECK (version_number > 0),
    CONSTRAINT quiz_versions_status_check CHECK (status IN ('DRAFT', 'PUBLISHED', 'ARCHIVED')),
    CONSTRAINT quiz_versions_settings_object CHECK (jsonb_typeof(settings_json) = 'object'),
    CONSTRAINT quiz_versions_published_check CHECK (
        (status = 'PUBLISHED' AND published_at IS NOT NULL)
        OR (status <> 'PUBLISHED' AND published_at IS NULL)
    ),
    UNIQUE (quiz_id, version_number),
    UNIQUE (id, quiz_id)
);
CREATE UNIQUE INDEX quiz_versions_one_draft_idx ON quiz_versions (quiz_id) WHERE status = 'DRAFT';
CREATE INDEX quiz_versions_quiz_status_idx ON quiz_versions (quiz_id, status);

CREATE TABLE quiz_questions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    quiz_version_id uuid NOT NULL REFERENCES quiz_versions (id) ON DELETE RESTRICT,
    prompt_json jsonb NOT NULL DEFAULT '{}'::jsonb,
    question_type varchar(30) NOT NULL DEFAULT 'MULTIPLE_CHOICE',
    points numeric(12,3) NOT NULL DEFAULT 1,
    position integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quiz_questions_prompt_object CHECK (jsonb_typeof(prompt_json) = 'object'),
    CONSTRAINT quiz_questions_type_check CHECK (question_type = 'MULTIPLE_CHOICE'),
    CONSTRAINT quiz_questions_points_check CHECK (points >= 0),
    CONSTRAINT quiz_questions_position_check CHECK (position >= 0),
    UNIQUE (id, quiz_version_id)
);
CREATE INDEX quiz_questions_version_position_idx ON quiz_questions (quiz_version_id, position);

CREATE TABLE quiz_options (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id uuid NOT NULL REFERENCES quiz_questions (id) ON DELETE RESTRICT,
    content_json jsonb NOT NULL DEFAULT '{}'::jsonb,
    is_correct boolean NOT NULL DEFAULT false,
    position integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT quiz_options_content_object CHECK (jsonb_typeof(content_json) = 'object'),
    CONSTRAINT quiz_options_position_check CHECK (position >= 0),
    UNIQUE (id, question_id)
);
CREATE INDEX quiz_options_question_position_idx ON quiz_options (question_id, position);
