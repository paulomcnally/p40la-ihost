-- SPEC-191: rollback de la clasificación de vehículos.
-- El down pierde la clasificación por diseño; no borra filas ni datos hijos.

ALTER TABLE autos DROP COLUMN vehicle_type;
