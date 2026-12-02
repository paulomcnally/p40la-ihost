-- SQLite no permite eliminar una columna indexada: primero el índice.
DROP INDEX IF EXISTS idx_transactions_document_ref;

ALTER TABLE transactions DROP COLUMN document_ref;
