-- SPEC-176: referencia de documento/factura como dato de primera clase.
-- El índice es parcial y NO único: una factura puede separarse en varias
-- líneas y dos emisores pueden compartir numeración. La unicidad la aplica
-- la tool, no el esquema.
ALTER TABLE transactions ADD COLUMN document_ref TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_transactions_document_ref
    ON transactions(document_ref)
    WHERE document_ref <> '' AND deleted_at IS NULL;
