-- SPEC-167 (ampliación): alquileres de vehículos por día.
CREATE TABLE auto_rentals (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    start_date TEXT NOT NULL,
    end_date TEXT NOT NULL,
    daily_amount REAL NOT NULL DEFAULT 0,
    currency_id INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid')),
    tenant TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    paid_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (auto_id) REFERENCES autos(id),
    FOREIGN KEY (currency_id) REFERENCES currencies(id),
    CHECK (end_date >= start_date),
    CHECK (daily_amount >= 0)
);

CREATE INDEX IF NOT EXISTS idx_auto_rentals_auto_id ON auto_rentals(auto_id);
CREATE INDEX IF NOT EXISTS idx_auto_rentals_dates ON auto_rentals(start_date, end_date);
CREATE INDEX IF NOT EXISTS idx_auto_rentals_status ON auto_rentals(status);
