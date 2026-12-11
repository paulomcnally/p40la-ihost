-- SPEC-189: eventos cronológicos por reclamo de seguro y evidencia adjunta.
-- Migración aditiva: no reescribe datos existentes ni toca auto_claims.

CREATE TABLE IF NOT EXISTS auto_claim_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    claim_id INTEGER NOT NULL,
    event_on TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (claim_id) REFERENCES auto_claims(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_auto_claim_events_claim_date
    ON auto_claim_events(claim_id, event_on DESC, id DESC);

CREATE TABLE IF NOT EXISTS auto_claim_event_attachments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id INTEGER NOT NULL,
    media_type TEXT NOT NULL CHECK (media_type IN ('image', 'document', 'video')),
    file_name TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    size_bytes INTEGER NOT NULL CHECK (size_bytes > 0),
    sha256 TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (event_id) REFERENCES auto_claim_events(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_auto_claim_event_attachments_event
    ON auto_claim_event_attachments(event_id, id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_auto_claim_event_attachments_dedupe
    ON auto_claim_event_attachments(event_id, sha256) WHERE sha256 <> '';
