-- SPEC-191: clasificación de vehículos y funciones aplicables por tipo.
-- Migración metadata-only: no reescribe filas; las existentes quedan en 'car'.

ALTER TABLE autos ADD COLUMN vehicle_type TEXT NOT NULL DEFAULT 'car'
    CHECK (vehicle_type IN ('car', 'motorcycle', 'bicycle', 'e_scooter', 'other'));
