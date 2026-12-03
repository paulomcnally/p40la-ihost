-- SPEC-180: revertir los gastos comunes del residencial.
DROP INDEX IF EXISTS idx_residential_expenses_home_date;
DROP INDEX IF EXISTS idx_residential_expenses_residential_date;
DROP TABLE IF EXISTS residential_expenses;
