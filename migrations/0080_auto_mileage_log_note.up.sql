-- SPEC-193: comentario opcional y versión de la foto por registro de kilometraje.

ALTER TABLE auto_mileage_logs ADD COLUMN note TEXT;
ALTER TABLE auto_mileage_logs ADD COLUMN photo_updated_at DATETIME;
