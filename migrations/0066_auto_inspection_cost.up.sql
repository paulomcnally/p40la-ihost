-- SPEC-167: costo monetario de las inspecciones mecánicas.
ALTER TABLE auto_inspections ADD COLUMN amount REAL NOT NULL DEFAULT 0 CHECK (amount >= 0);
ALTER TABLE auto_inspections ADD COLUMN currency_id INTEGER REFERENCES currencies(id);
