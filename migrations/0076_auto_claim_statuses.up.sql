-- SPEC-188: nuevos estados de reclamos (in_progress, cancelled, approved).
-- SQLite no permite modificar el CHECK de status con ALTER TABLE, así que se
-- reconstruye auto_claims conservando IDs, datos, índices y el vínculo
-- auto_maintenances.claim_id.

PRAGMA defer_foreign_keys=ON;

CREATE TABLE auto_claims_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    service_id INTEGER NOT NULL,
    coverage_type TEXT NOT NULL CHECK (coverage_type IN ('daños_a_terceros', 'full_cover')),
    claim_number TEXT NOT NULL DEFAULT '',
    occurred_on TEXT NOT NULL,
    submitted_on TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'in_progress'
        CHECK (status IN ('in_progress', 'cancelled', 'approved')),
    claimed_amount REAL NOT NULL DEFAULT 0 CHECK (claimed_amount >= 0),
    approved_amount REAL NOT NULL DEFAULT 0 CHECK (approved_amount >= 0),
    currency_id INTEGER NOT NULL,
    resolved_on TEXT,
    notes TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (auto_id) REFERENCES autos(id) ON DELETE CASCADE,
    FOREIGN KEY (service_id) REFERENCES services(id) ON DELETE RESTRICT,
    FOREIGN KEY (currency_id) REFERENCES currencies(id)
);

INSERT INTO auto_claims_new (
    id, auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on,
    description, status, claimed_amount, approved_amount, currency_id, resolved_on,
    notes, created_at, updated_at
)
SELECT
    id, auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on,
    description,
    CASE status
        WHEN 'submitted' THEN 'in_progress'
        WHEN 'rejected' THEN 'cancelled'
        ELSE status
    END,
    claimed_amount, approved_amount, currency_id, resolved_on, notes, created_at, updated_at
FROM auto_claims;

DROP TABLE auto_claims;
ALTER TABLE auto_claims_new RENAME TO auto_claims;

CREATE INDEX IF NOT EXISTS idx_auto_claims_auto_date
    ON auto_claims(auto_id, occurred_on DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_auto_claims_service
    ON auto_claims(service_id);

-- Conservar el contador de AUTOINCREMENT.
DELETE FROM sqlite_sequence WHERE name IN ('auto_claims', 'auto_claims_new');
INSERT INTO sqlite_sequence (name, seq)
SELECT 'auto_claims', COALESCE(MAX(id), 0) FROM auto_claims;

PRAGMA foreign_key_check;
