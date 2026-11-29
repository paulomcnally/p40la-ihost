-- SPEC-169: un año de inspección puede marcarse como ignorado.
-- SQLite < 3.53 no permite quitar NOT NULL ni cambiar el CHECK con ALTER TABLE,
-- por eso se reconstruye la tabla siguiendo el procedimiento oficial y el
-- precedente de 0064.

PRAGMA defer_foreign_keys=ON;

CREATE TABLE auto_inspections_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    performed_at TEXT,
    inspection_year INTEGER NOT NULL,
    institution_id INTEGER,
    result TEXT NOT NULL CHECK (result IN ('approved', 'rejected', 'ignored')),
    notes TEXT NOT NULL DEFAULT '',
    amount REAL NOT NULL DEFAULT 0 CHECK (amount >= 0),
    currency_id INTEGER REFERENCES currencies(id),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (auto_id) REFERENCES autos(id) ON DELETE CASCADE,
    FOREIGN KEY (institution_id) REFERENCES institutions(id),
    CHECK (
        (result IN ('approved', 'rejected')
            AND performed_at IS NOT NULL
            AND institution_id IS NOT NULL)
        OR
        (result = 'ignored'
            AND performed_at IS NULL
            AND institution_id IS NULL
            AND amount = 0
            AND currency_id IS NULL)
    )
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
CREATE UNIQUE INDEX IF NOT EXISTS idx_auto_inspections_ignored_year
    ON auto_inspections(auto_id, inspection_year) WHERE result = 'ignored';

-- Conservar el contador de AUTOINCREMENT.
DELETE FROM sqlite_sequence WHERE name IN ('auto_inspections', 'auto_inspections_new');
INSERT INTO sqlite_sequence (name, seq)
SELECT 'auto_inspections', COALESCE(MAX(id), 0) FROM auto_inspections;

PRAGMA foreign_key_check;
