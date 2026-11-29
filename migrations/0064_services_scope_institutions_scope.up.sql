-- SPEC-167: separa el destino del servicio (casa o auto) de su imputación de
-- gasto. Rebuild de services porque SQLite < 3.53 no permite quitar NOT NULL
-- ni agregar un CHECK multi-columna con ALTER TABLE.

PRAGMA defer_foreign_keys=ON;

CREATE TABLE services_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    scope TEXT NOT NULL DEFAULT 'home' CHECK (scope IN ('home', 'auto')),
    home_id INTEGER,
    auto_id INTEGER,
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
    FOREIGN KEY (auto_id) REFERENCES autos(id),
    FOREIGN KEY (currency_id) REFERENCES currencies(id),
    CHECK (
        (scope = 'home' AND home_id IS NOT NULL AND auto_id IS NULL)
        OR
        (scope = 'auto' AND home_id IS NULL AND auto_id IS NOT NULL)
    )
);

INSERT INTO services_new (
    id, scope, home_id, auto_id, name, institution, currency_id, frequency,
    suggested_amount, active, icon_key, deleted_at, created_at, updated_at,
    billing_type, billing_day, auto_generate, institution_id, institution_analyzer_id,
    start_date, end_date, is_recurring, webhook_uuid, last_webhook_request,
    automation_account_id
)
SELECT
    id, 'home', home_id, NULL, name, institution, currency_id, frequency,
    suggested_amount, active, icon_key, deleted_at, created_at, updated_at,
    billing_type, billing_day, auto_generate, institution_id, institution_analyzer_id,
    start_date, end_date, is_recurring, webhook_uuid, last_webhook_request,
    automation_account_id
FROM services;

DROP TABLE services;
ALTER TABLE services_new RENAME TO services;

CREATE INDEX IF NOT EXISTS idx_services_scope ON services(scope);
CREATE INDEX IF NOT EXISTS idx_services_home_id ON services(home_id);
CREATE INDEX IF NOT EXISTS idx_services_auto_id ON services(auto_id);
CREATE INDEX IF NOT EXISTS idx_services_deleted_at ON services(deleted_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_services_webhook_uuid ON services(webhook_uuid) WHERE webhook_uuid IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_services_automation_account_id ON services(automation_account_id);

ALTER TABLE institutions ADD COLUMN scope TEXT NOT NULL DEFAULT 'both' CHECK (scope IN ('home', 'auto', 'both'));
CREATE INDEX IF NOT EXISTS idx_institutions_scope ON institutions(scope);

PRAGMA foreign_key_check;
