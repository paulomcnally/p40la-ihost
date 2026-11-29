-- SPEC-167 down: restaura home_id NOT NULL. Los servicios de auto se asignan a
-- la casa de menor id (pérdida documentada: dejan de imputarse al vehículo).

PRAGMA defer_foreign_keys=ON;

UPDATE services
SET scope = 'home',
    home_id = (SELECT MIN(id) FROM homes),
    auto_id = NULL
WHERE home_id IS NULL OR scope = 'auto';

CREATE TABLE services_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    home_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    institution TEXT,
    currency_id INTEGER NOT NULL,
    frequency TEXT NOT NULL CHECK (frequency IN ('monthly', 'yearly')),
    suggested_amount REAL NOT NULL,
    active BOOLEAN DEFAULT 1,
    icon_key TEXT NOT NULL,
    deleted_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    billing_type TEXT NOT NULL DEFAULT 'variable' CHECK (billing_type IN ('fixed', 'variable')),
    billing_day INTEGER DEFAULT 1 CHECK (billing_day BETWEEN 1 AND 31),
    auto_generate BOOLEAN DEFAULT 0,
    institution_id INTEGER REFERENCES institutions(id),
    institution_analyzer_id INTEGER REFERENCES institution_analyzers(id),
    start_date TEXT,
    end_date TEXT,
    is_recurring BOOLEAN DEFAULT 0,
    webhook_uuid TEXT,
    last_webhook_request TIMESTAMP,
    automation_account_id INTEGER,
    FOREIGN KEY (home_id) REFERENCES homes(id),
    FOREIGN KEY (currency_id) REFERENCES currencies(id)
);

INSERT INTO services_new (
    id, home_id, name, institution, currency_id, frequency, suggested_amount,
    active, icon_key, deleted_at, created_at, updated_at, billing_type,
    billing_day, auto_generate, institution_id, institution_analyzer_id,
    start_date, end_date, is_recurring, webhook_uuid, last_webhook_request,
    automation_account_id
)
SELECT
    id, home_id, name, institution, currency_id, frequency, suggested_amount,
    active, icon_key, deleted_at, created_at, updated_at, billing_type,
    billing_day, auto_generate, institution_id, institution_analyzer_id,
    start_date, end_date, is_recurring, webhook_uuid, last_webhook_request,
    automation_account_id
FROM services;

DROP TABLE services;
ALTER TABLE services_new RENAME TO services;

CREATE INDEX IF NOT EXISTS idx_services_home_id ON services(home_id);
CREATE INDEX IF NOT EXISTS idx_services_deleted_at ON services(deleted_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_services_webhook_uuid ON services(webhook_uuid) WHERE webhook_uuid IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_services_automation_account_id ON services(automation_account_id);

DROP INDEX IF EXISTS idx_institutions_scope;
ALTER TABLE institutions DROP COLUMN scope;

PRAGMA foreign_key_check;
