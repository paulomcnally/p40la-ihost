-- SPEC-187: reclamos en seguros de vehículos y vínculo con reparaciones.
-- Migración aditiva y reversible: crea auto_claims y agrega
-- auto_maintenances.claim_id como vínculo nullable con la reparación.

CREATE TABLE IF NOT EXISTS auto_claims (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    service_id INTEGER NOT NULL,
    coverage_type TEXT NOT NULL CHECK (coverage_type IN ('daños_a_terceros', 'full_cover')),
    claim_number TEXT NOT NULL DEFAULT '',
    occurred_on TEXT NOT NULL,
    submitted_on TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted', 'approved', 'rejected')),
    claimed_amount REAL NOT NULL DEFAULT 0 CHECK (claimed_amount >= 0),
    approved_amount REAL NOT NULL DEFAULT 0 CHECK (approved_amount >= 0),
    currency_id INTEGER NOT NULL,
    resolved_on TEXT,
    notes TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (auto_id) REFERENCES autos(id) ON DELETE CASCADE,
    FOREIGN KEY (service_id) REFERENCES services(id) ON DELETE RESTRICT,
    FOREIGN KEY (currency_id) REFERENCES currencies(id)
);

CREATE INDEX IF NOT EXISTS idx_auto_claims_auto_date
    ON auto_claims(auto_id, occurred_on DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_auto_claims_service
    ON auto_claims(service_id);

ALTER TABLE auto_maintenances
    ADD COLUMN claim_id INTEGER REFERENCES auto_claims(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_auto_maintenances_claim
    ON auto_maintenances(claim_id);
