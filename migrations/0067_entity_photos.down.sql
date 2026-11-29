-- SPEC-167: revertir las columnas de foto de autos y casas.
ALTER TABLE homes DROP COLUMN photo_updated_at;
ALTER TABLE autos DROP COLUMN photo_updated_at;
