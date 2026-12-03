-- SPEC-180: gastos comunes del residencial (pagos de un solo pago).
-- home_id es opcional: identifica la casa que asume el gasto. Sin casa, el
-- gasto es general del residencial y no se imputa a ninguna vivienda.

CREATE TABLE IF NOT EXISTS residential_expenses (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    residential_id INTEGER NOT NULL,
    home_id INTEGER,
    concept TEXT NOT NULL,
    kind TEXT NOT NULL DEFAULT 'other'
        CHECK (kind IN ('maintenance', 'security', 'cleaning', 'fee', 'other')),
    amount REAL NOT NULL CHECK (amount > 0),
    currency_id INTEGER NOT NULL,
    expense_date TEXT NOT NULL,
    paid INTEGER NOT NULL DEFAULT 0,
    paid_at DATETIME,
    notes TEXT NOT NULL DEFAULT '',
    deleted_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (residential_id) REFERENCES residentials(id),
    FOREIGN KEY (home_id) REFERENCES homes(id),
    FOREIGN KEY (currency_id) REFERENCES currencies(id)
);

CREATE INDEX IF NOT EXISTS idx_residential_expenses_residential_date
    ON residential_expenses(residential_id, expense_date)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_residential_expenses_home_date
    ON residential_expenses(home_id, expense_date)
    WHERE deleted_at IS NULL;
