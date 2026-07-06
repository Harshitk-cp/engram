-- 026_currency_axis.up.sql
-- Split the single confidence scalar into independent axes (issue #7).
--
-- Historically `confidence` conflated three things: the calibration signal
-- (how right a belief is), time decay (how fresh it is), and retrieval ranking.
-- The decay worker mutated `confidence` on a schedule, which contaminated the
-- calibration sample (predicted = a value decay had already dragged toward the
-- floor) and let stale beliefs silently drop below the recall floor.
--
-- This column carries the *currency* axis: a freshness score that the decay
-- worker moves instead of confidence. `confidence` now means EVIDENCE only —
-- it changes solely on supporting/contradicting observations, never on elapsed
-- time — so calibration is invariant to time with no new evidence. Salience
-- (retrieval ranking) is derived at query time from evidence x currency.
--
-- Existing rows seed to 1.0 (fully current); staleness accrues from now on.
BEGIN;

ALTER TABLE memories
    ADD COLUMN IF NOT EXISTS currency REAL NOT NULL DEFAULT 1.0
        CHECK (currency >= 0 AND currency <= 1);

COMMIT;
