-- SPEC-175: tipo de combustible del auto, gasolineras como instituciones y
-- registro de cargas de combustible.

ALTER TABLE autos ADD COLUMN fuel_type TEXT NOT NULL DEFAULT ''
    CHECK (fuel_type IN ('', 'gasoline', 'diesel', 'electric'));

INSERT OR IGNORE INTO institution_categories (key, name, description, icon_key)
VALUES ('gas_station', 'Gasolineras', 'Estaciones de servicio y combustible', 'fuel');

CREATE TABLE IF NOT EXISTS auto_fuel_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    filled_on TEXT NOT NULL,
    fuel_type TEXT NOT NULL CHECK (fuel_type IN ('gasoline', 'diesel')),
    quantity REAL NOT NULL CHECK (quantity > 0),
    unit TEXT NOT NULL CHECK (unit IN ('liters', 'gallons')),
    amount REAL NOT NULL CHECK (amount > 0),
    currency_id INTEGER NOT NULL,
    institution_id INTEGER NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (auto_id) REFERENCES autos(id) ON DELETE CASCADE,
    FOREIGN KEY (currency_id) REFERENCES currencies(id),
    FOREIGN KEY (institution_id) REFERENCES institutions(id)
);

CREATE INDEX IF NOT EXISTS idx_auto_fuel_logs_auto_date
    ON auto_fuel_logs(auto_id, filled_on DESC, id DESC);
