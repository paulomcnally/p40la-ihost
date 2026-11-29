-- SPEC-169 down: el esquema anterior no puede representar ignorados.
-- Se eliminan sus adjuntos lógicos y las filas ignoradas (pérdida documentada).
-- Los registros approved/rejected se preservan intactos.

PRAGMA defer_foreign_keys=ON;

DELETE FROM auto_attachments
WHERE owner_type = 'inspection'
  AND owner_id IN (SELECT id FROM auto_inspections WHERE result = 'ignored');

DELETE FROM auto_inspections WHERE result = 'ignored';

CREATE TABLE auto_inspections_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    performed_at TEXT NOT NULL,
    inspection_year INTEGER NOT NULL,
    institution_id INTEGER NOT NULL,
    result TEXT NOT NULL CHECK (result IN ('approved', 'rejected')),
    notes TEXT NOT NULL DEFAULT '',
    amount REAL NOT NULL DEFAULT 0 CHECK (amount >= 0),
    currency_id INTEGER REFERENCES currencies(id),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (auto_id) REFERENCES autos(id) ON DELETE CASCADE,
    FOREIGN KEY (institution_id) REFERENCES institutions(id)
);

INSERT INTO auto_inspections_new
    (id, auto_id, performed_at, inspection_year, institution_id, result, notes, amount, currency_id, created_at, updated_at)
SELECT
    id, auto_id, performed_at, inspection_year, institution_id, result, notes, amount, currency_id, created_at, updated_at
FROM auto_inspections;

DROP TABLE auto_inspections;
ALTER TABLE auto_inspections_new RENAME TO auto_inspections;

CREATE INDEX IF NOT EXISTS idx_auto_inspections_auto_year
    ON auto_inspections(auto_id, inspection_year DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_auto_inspections_institution
    ON auto_inspections(institution_id);

DELETE FROM sqlite_sequence WHERE name IN ('auto_inspections', 'auto_inspections_new');
INSERT INTO sqlite_sequence (name, seq)
SELECT 'auto_inspections', COALESCE(MAX(id), 0) FROM auto_inspections;

PRAGMA foreign_key_check;
