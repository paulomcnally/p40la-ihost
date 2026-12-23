-- SPEC-192: barras del indicador de combustible del vehículo y registro de
-- kilometraje con nivel de combustible en barras.

ALTER TABLE autos ADD COLUMN fuel_bars INTEGER
    CHECK (fuel_bars IS NULL OR (fuel_bars >= 2 AND fuel_bars <= 20));

CREATE TABLE IF NOT EXISTS auto_mileage_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    mileage INTEGER NOT NULL CHECK (mileage > 0),
    recorded_at TEXT NOT NULL,
    fuel_level REAL CHECK (fuel_level IS NULL OR fuel_level >= 1.0),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (auto_id) REFERENCES autos(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_auto_mileage_logs_auto_recorded
    ON auto_mileage_logs(auto_id, recorded_at DESC, id DESC);
