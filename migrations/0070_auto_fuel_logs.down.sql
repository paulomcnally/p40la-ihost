DROP INDEX IF EXISTS idx_auto_fuel_logs_auto_date;
DROP TABLE IF EXISTS auto_fuel_logs;

DELETE FROM institution_categories
WHERE key = 'gas_station'
  AND NOT EXISTS (
      SELECT 1 FROM institutions i WHERE i.category_id = institution_categories.id
  );

ALTER TABLE autos DROP COLUMN fuel_type;
