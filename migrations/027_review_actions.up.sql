-- 027_review_actions: record human review decisions on the audit chain.
--
-- When a reviewer works the review queue, their decision is itself a first-class,
-- tamper-evident mutation:
--   reverify       — a human confirmed a stale-flagged belief is still current
--                    (freshness/currency reset, review flag cleared)
--   review_dismiss — a human dismissed the staleness flag without changing the belief
--
-- These join the existing mutation_type set so "show me every human review
-- decision on this belief" is answerable straight from the audit log.

BEGIN;

ALTER TABLE mutation_log DROP CONSTRAINT IF EXISTS mutation_log_mutation_type_check;
ALTER TABLE mutation_log ADD CONSTRAINT mutation_log_mutation_type_check
    CHECK (mutation_type IN ('feedback', 'outcome', 'decay', 'reinforcement', 'contradiction',
                             'deletion', 'archive', 'admin_override', 'redaction',
                             'quarantine', 'quarantine_release', 'quarantine_reject',
                             'reverify', 'review_dismiss'));

COMMIT;
