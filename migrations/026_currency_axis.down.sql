-- 026_currency_axis.down.sql
BEGIN;

ALTER TABLE memories DROP COLUMN IF EXISTS currency;

COMMIT;
