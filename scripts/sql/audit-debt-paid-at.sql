-- Auditoría de fechas de pago de cuotas de deuda (SPEC-185).
--
-- SOLO LECTURA. Ejecutar siempre sobre una copia de producción en /tmp
-- (DATA-PRODCOPY):
--
--   sudo sqlite3 /app/data/app.db ".backup '/tmp/paidat-audit.db'"
--   sqlite3 /tmp/paidat-audit.db ".read scripts/sql/audit-debt-paid-at.sql"
--
-- Una carga masiva puede dejar muchas cuotas de la misma deuda con la misma
-- fecha de pago. Si los vencimientos están dispersos, la fecha es sospechosa:
-- el badge de puntualidad (paid_at - due_date) muestra días de atraso falsos.

-- 1. Grupos sospechosos: >= 3 cuotas pagadas con la misma fecha de pago y
--    vencimientos que abarcan más de 60 días.
SELECT
  debt_id,
  substr(paid_at, 1, 10) AS paid_at_date,
  COUNT(*) AS paid_bills,
  CAST(julianday(MAX(due_date)) - julianday(MIN(due_date)) AS INTEGER) AS due_date_span_days
FROM debt_bills
WHERE status = 'paid' AND deleted_at IS NULL
GROUP BY debt_id, substr(paid_at, 1, 10)
HAVING COUNT(*) >= 3
   AND CAST(julianday(MAX(due_date)) - julianday(MIN(due_date)) AS INTEGER) > 60
ORDER BY paid_bills DESC, due_date_span_days DESC;

-- 2. Formatos de paid_at: todos deberían ser YYYY-MM-DD.
SELECT
  CASE
    WHEN length(paid_at) = 10 THEN 'YYYY-MM-DD'
    WHEN paid_at LIKE '%+0000 UTC' THEN 'go_time_utc'
    WHEN paid_at LIKE '____-__-__ __:__:__' THEN 'datetime'
    ELSE 'other'
  END AS paid_at_format,
  COUNT(*) AS paid_bills
FROM debt_bills
WHERE status = 'paid' AND deleted_at IS NULL
GROUP BY paid_at_format
ORDER BY paid_bills DESC;

-- 3. Cuotas pagadas cuya fecha no es legible por date().
SELECT COUNT(*) AS unreadable_paid_at
FROM debt_bills
WHERE status = 'paid'
  AND deleted_at IS NULL
  AND date(paid_at) IS NULL;
