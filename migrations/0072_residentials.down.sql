-- SPEC-180: revertir la pertenencia de la casa y eliminar los residenciales.

-- SQLite no permite eliminar una columna indexada: primero el índice.
DROP INDEX IF EXISTS idx_homes_residential;

ALTER TABLE homes DROP COLUMN residential_id;

DROP INDEX IF EXISTS ux_residentials_name;
DROP TABLE IF EXISTS residentials;
