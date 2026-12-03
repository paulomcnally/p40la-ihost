-- SPEC-180 (P1): revertir la etiqueta de residencial en servicios.
DROP INDEX IF EXISTS idx_services_residential;

ALTER TABLE services DROP COLUMN residential_id;
