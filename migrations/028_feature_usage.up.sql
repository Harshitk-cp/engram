BEGIN;

-- Per-org monthly counters for the managed-compute Studio features (Ask, Import).
-- These meter LLM/embedding COGS and back the gate + overage logic in the
-- EnforceAskQuota / EnforceImportQuota middleware.
ALTER TABLE usage_counters
    ADD COLUMN IF NOT EXISTS asks    BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS imports BIGINT NOT NULL DEFAULT 0;

COMMIT;
