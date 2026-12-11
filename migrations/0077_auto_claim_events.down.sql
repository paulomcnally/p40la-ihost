-- SPEC-189: rollback de eventos y evidencia de reclamos.

DROP INDEX IF EXISTS idx_auto_claim_event_attachments_dedupe;
DROP INDEX IF EXISTS idx_auto_claim_event_attachments_event;
DROP TABLE IF EXISTS auto_claim_event_attachments;
DROP INDEX IF EXISTS idx_auto_claim_events_claim_date;
DROP TABLE IF EXISTS auto_claim_events;
