-- SPEC-180 (P1): etiqueta de gasto común del residencial en servicios
-- recurrentes. El servicio sigue perteneciendo a una casa y facturándose por
-- el motor de Servicios; la etiqueta solo lo agrupa en el tab del residencial.

ALTER TABLE services ADD COLUMN residential_id INTEGER REFERENCES residentials(id);

CREATE INDEX IF NOT EXISTS idx_services_residential
    ON services(residential_id)
    WHERE deleted_at IS NULL;
