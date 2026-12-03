-- Values editable from the application, such as the Roboflow API key. Stored as
-- plain text: protect access to the database and its backups.
CREATE TABLE IF NOT EXISTS settings (
    key         TEXT PRIMARY KEY,
    value       TEXT NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Training photos already sent to a Roboflow project.
CREATE TABLE IF NOT EXISTS roboflow_uploads (
    project     TEXT NOT NULL,
    file        TEXT NOT NULL,
    size        BIGINT NOT NULL,
    duplicate   BOOLEAN NOT NULL DEFAULT FALSE,
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (project, file, size)
);

-- Logged-in browsers. Only a hash of the cookie value is kept, so a leaked
-- database does not give anyone a session.
CREATE TABLE IF NOT EXISTS sessions (
    id_hash     TEXT PRIMARY KEY,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at  TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS skus (
    id          BIGSERIAL PRIMARY KEY,
    code        TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    barcode     TEXT,
    active      BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS stations (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS orders (
    id          BIGSERIAL PRIMARY KEY,
    order_no    TEXT NOT NULL UNIQUE,
    status      TEXT NOT NULL DEFAULT 'open'
                CHECK (status IN ('open','verified','cancelled')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS order_items (
    order_id    BIGINT NOT NULL REFERENCES orders(id),
    sku_id      BIGINT NOT NULL REFERENCES skus(id),
    qty         INT NOT NULL CHECK (qty > 0),
    PRIMARY KEY (order_id, sku_id)
);

CREATE TABLE IF NOT EXISTS verifications (
    id              BIGSERIAL PRIMARY KEY,
    order_id        BIGINT NOT NULL REFERENCES orders(id),
    station_id      BIGINT NOT NULL REFERENCES stations(id),
    status          TEXT NOT NULL
                    CHECK (status IN ('PENDING','MATCH','MISMATCH','NEED_REVIEW','ERROR')),
    reason          TEXT,
    expected        JSONB NOT NULL,
    detected        JSONB,
    items           JSONB,
    detector_ver    TEXT,
    classifier_ver  TEXT,
    thresholds      JSONB,
    duration_ms     INT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS one_pending_per_station
    ON verifications (station_id) WHERE status = 'PENDING';

CREATE TABLE IF NOT EXISTS verification_frames (
    id              BIGSERIAL PRIMARY KEY,
    verification_id BIGINT NOT NULL REFERENCES verifications(id),
    image_path      TEXT NOT NULL,
    width           INT NOT NULL,
    height          INT NOT NULL,
    quality_ok      BOOLEAN NOT NULL,
    quality_note    TEXT,
    detections      JSONB NOT NULL DEFAULT '[]'
);

CREATE TABLE IF NOT EXISTS overrides (
    id              BIGSERIAL PRIMARY KEY,
    verification_id BIGINT NOT NULL UNIQUE REFERENCES verifications(id),
    supervisor      TEXT NOT NULL,
    reason          TEXT NOT NULL,
    note            TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS capture_sessions (
    id          BIGSERIAL PRIMARY KEY,
    sku_id      BIGINT NOT NULL REFERENCES skus(id),
    purpose     TEXT NOT NULL CHECK (purpose IN ('train','test')),
    created_by  TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS training_images (
    id          BIGSERIAL PRIMARY KEY,
    session_id  BIGINT NOT NULL REFERENCES capture_sessions(id),
    image_path  TEXT NOT NULL,
    suspect_sku TEXT,
    status      TEXT NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending','accepted','rejected'))
);

CREATE TABLE IF NOT EXISTS model_versions (
    id               BIGSERIAL PRIMARY KEY,
    version          TEXT NOT NULL UNIQUE,
    status           TEXT NOT NULL
                     CHECK (status IN ('training','failed','rejected','ready','active','retired')),
    sku_codes        JSONB NOT NULL,
    baseline_version TEXT,
    image_ids        JSONB,
    metrics          JSONB,
    reasons          JSONB,
    file_path        TEXT,
    activated_by     TEXT,
    activated_at     TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS one_active_model
    ON model_versions (status) WHERE status = 'active';

CREATE UNIQUE INDEX IF NOT EXISTS one_training_job
    ON model_versions (status) WHERE status = 'training';
