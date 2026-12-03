---
type: spec
status: draft
tags: [ptbji, arsitektur, database]
---

# Database (PostgreSQL)

> [!note] Acuan terbaru
> Skema yang dipakai ada di `backend/internal/app/schema.sql`. Ada kolom tambahan dibanding rancangan di bawah.

```sql
CREATE TABLE skus (
    id          BIGSERIAL PRIMARY KEY,
    code        TEXT NOT NULL UNIQUE,        -- SKU_001
    name        TEXT NOT NULL,
    barcode     TEXT,
    active      BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE stations (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE
);

CREATE TABLE orders (
    id          BIGSERIAL PRIMARY KEY,
    order_no    TEXT NOT NULL UNIQUE,
    status      TEXT NOT NULL DEFAULT 'open'
                CHECK (status IN ('open','verified','cancelled')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE order_items (
    order_id    BIGINT NOT NULL REFERENCES orders(id),
    sku_id      BIGINT NOT NULL REFERENCES skus(id),
    qty         INT NOT NULL CHECK (qty > 0),
    PRIMARY KEY (order_id, sku_id)
);

CREATE TABLE verifications (
    id              BIGSERIAL PRIMARY KEY,
    order_id        BIGINT NOT NULL REFERENCES orders(id),
    station_id      BIGINT NOT NULL REFERENCES stations(id),
    status          TEXT NOT NULL
                    CHECK (status IN ('PENDING','MATCH','MISMATCH','NEED_REVIEW','ERROR')),
    reason          TEXT,                    -- aturan yang memicu status
    expected        JSONB NOT NULL,          -- snapshot order saat verifikasi
    detected        JSONB,
    detector_ver    TEXT,
    classifier_ver  TEXT,
    thresholds      JSONB,
    duration_ms     INT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX one_pending_per_station
    ON verifications (station_id) WHERE status = 'PENDING';

CREATE TABLE verification_frames (
    id              BIGSERIAL PRIMARY KEY,
    verification_id BIGINT NOT NULL REFERENCES verifications(id),
    image_path      TEXT NOT NULL,
    quality_ok      BOOLEAN NOT NULL,
    quality_note    TEXT,
    detections      JSONB NOT NULL DEFAULT '[]'
);

CREATE TABLE overrides (
    id              BIGSERIAL PRIMARY KEY,
    verification_id BIGINT NOT NULL UNIQUE REFERENCES verifications(id),
    supervisor      TEXT NOT NULL,
    reason          TEXT NOT NULL,
    note            TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

## Tabel fitur training

```sql
CREATE TABLE capture_sessions (
    id          BIGSERIAL PRIMARY KEY,
    sku_id      BIGINT NOT NULL REFERENCES skus(id),
    purpose     TEXT NOT NULL CHECK (purpose IN ('train','test')),
    created_by  TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE training_images (
    id          BIGSERIAL PRIMARY KEY,
    session_id  BIGINT NOT NULL REFERENCES capture_sessions(id),
    image_path  TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending','accepted','rejected'))
);

CREATE TABLE model_versions (
    id           BIGSERIAL PRIMARY KEY,
    version      TEXT NOT NULL UNIQUE,       -- cls-v2
    status       TEXT NOT NULL
                 CHECK (status IN ('queued','training','failed','rejected','ready','active','retired')),
    sku_codes    JSONB NOT NULL,             -- SKU yang dikenali versi ini
    image_ids    JSONB,                      -- data yang dipakai
    metrics      JSONB,                      -- hasil uji regresi
    thresholds   JSONB,
    file_path    TEXT,
    activated_by TEXT,
    activated_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX one_active_model
    ON model_versions (status) WHERE status = 'active';
```

## Catatan desain
- `expected`, versi model, dan ambang disimpan per verifikasi supaya hasil lama bisa diaudit
- Retensi foto: usulan 90 hari, foto kasus override disimpan lebih lama (sepakati dengan klien)
