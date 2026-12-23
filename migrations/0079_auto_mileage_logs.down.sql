DROP INDEX IF EXISTS idx_auto_mileage_logs_auto_recorded;
DROP TABLE IF EXISTS auto_mileage_logs;
ALTER TABLE autos DROP COLUMN fuel_bars;
