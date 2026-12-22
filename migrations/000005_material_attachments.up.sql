CREATE TABLE material_attachments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    material_id uuid NOT NULL REFERENCES materials (id) ON DELETE RESTRICT,
    original_name varchar(255) NOT NULL,
    file_extension varchar(10) NOT NULL,
    mime_type varchar(100) NOT NULL,
    size_bytes bigint NOT NULL,
    storage_key varchar(512) NOT NULL,
    uploaded_by_account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT material_attachments_name_not_blank CHECK (btrim(original_name) <> ''),
    CONSTRAINT material_attachments_size_check CHECK (size_bytes > 0),
    CONSTRAINT material_attachments_extension_check CHECK (file_extension IN ('pdf', 'docx', 'pptx')),
    CONSTRAINT material_attachments_storage_key_unique UNIQUE (storage_key)
);

CREATE INDEX material_attachments_material_created_idx ON material_attachments (material_id, created_at);
