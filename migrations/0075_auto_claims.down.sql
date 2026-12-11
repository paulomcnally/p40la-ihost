-- SPEC-187: rollback de reclamos en seguros de vehículos.
DROP INDEX IF EXISTS idx_auto_maintenances_claim;
ALTER TABLE auto_maintenances DROP COLUMN claim_id;
DROP INDEX IF EXISTS idx_auto_claims_service;
DROP INDEX IF EXISTS idx_auto_claims_auto_date;
DROP TABLE IF EXISTS auto_claims;
