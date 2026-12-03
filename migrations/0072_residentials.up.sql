-- SPEC-180: residenciales y pertenencia de la casa.
-- Una casa pertenece a lo sumo a un residencial; el residencial agrupa las
-- casas que comparten áreas comunes y gastos.

CREATE TABLE IF NOT EXISTS residentials (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    address TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    active INTEGER NOT NULL DEFAULT 1,
    deleted_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- El nombre es único entre residenciales activos (sin distinguir mayúsculas).
CREATE UNIQUE INDEX IF NOT EXISTS ux_residentials_name
    ON residentials(lower(name))
    WHERE deleted_at IS NULL;

ALTER TABLE homes ADD COLUMN residential_id INTEGER REFERENCES residentials(id);

CREATE INDEX IF NOT EXISTS idx_homes_residential
    ON homes(residential_id)
    WHERE deleted_at IS NULL;
