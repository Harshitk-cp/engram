-- Revert 027: drop the review-decision mutation types, restoring the 023 set.
BEGIN;

ALTER TABLE mutation_log DROP CONSTRAINT IF EXISTS mutation_log_mutation_type_check;
ALTER TABLE mutation_log ADD CONSTRAINT mutation_log_mutation_type_check
    CHECK (mutation_type IN ('feedback', 'outcome', 'decay', 'reinforcement', 'contradiction',
                             'deletion', 'archive', 'admin_override', 'redaction',
                             'quarantine', 'quarantine_release', 'quarantine_reject'));

COMMIT;
