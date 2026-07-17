BEGIN;

-- Exclude routine confidence decay from the tamper-evident audit chain.
--
-- Decay is high-volume hourly system churn with no governance value; on real data
-- it is ~99% of the chain (18,687 of 18,922 mutations on the demo tenant). Sealing
-- it bloats the hash chain and makes full-chain verification cost and human review
-- meaningless at scale. Decay rows are still written to mutation_log (so a memory's
-- confidence history via explain_memory stays intact) but are left UNSEALED
-- (seq NULL) and excluded from the chain + verification. The chain is reserved for
-- governance events (writes, contradictions, redactions/erasures, deletions,
-- reviews). Forward-only: already-sealed decay rows keep their seq — removing them
-- would break the hash links.

-- ── chain trigger: skip decay ────────────────────────────────────────────────
CREATE OR REPLACE FUNCTION mutation_log_chain() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    v_tenant UUID := COALESCE(NEW.tenant_id, '00000000-0000-0000-0000-000000000000'::uuid);
    v_seq BIGINT;
    v_prev TEXT;
BEGIN
    -- Routine decay is not a governance event: log it, but do not seal it.
    IF NEW.mutation_type = 'decay' THEN
        RETURN NEW;
    END IF;
    PERFORM pg_advisory_xact_lock(hashtext(v_tenant::text));
    SELECT last_seq, last_hash INTO v_seq, v_prev FROM audit_chain_heads WHERE tenant_id = v_tenant;
    IF NOT FOUND THEN v_seq := 0; v_prev := ''; END IF;
    NEW.seq := v_seq + 1;
    NEW.prev_hash := v_prev;
    NEW.hash_version := 2;
    NEW.row_hash := audit_hash(audit_canon_v2(NEW));

    PERFORM set_config('engram.allow_head_write', '1', true);
    INSERT INTO audit_chain_heads(tenant_id, last_seq, last_hash)
        VALUES (v_tenant, NEW.seq, NEW.row_hash)
        ON CONFLICT (tenant_id) DO UPDATE SET last_seq = EXCLUDED.last_seq, last_hash = EXCLUDED.last_hash;
    PERFORM set_config('engram.allow_head_write', '0', true);
    RETURN NEW;
END $$;

-- ── verification: walk only sealed rows (unsealed decay is skipped) ───────────
DROP FUNCTION IF EXISTS verify_audit_chain(UUID);
CREATE FUNCTION verify_audit_chain(p_tenant UUID)
RETURNS TABLE(valid BOOLEAN, checked BIGINT, break_seq BIGINT, reason TEXT)
LANGUAGE plpgsql AS $$
DECLARE
    r mutation_log%ROWTYPE;
    v_prev TEXT := '';
    v_expect BIGINT := 0;
    v_count BIGINT := 0;
    v_calc TEXT;
    v_head_seq BIGINT;
    v_head_hash TEXT;
BEGIN
    FOR r IN SELECT * FROM mutation_log
             WHERE COALESCE(tenant_id, '00000000-0000-0000-0000-000000000000'::uuid) = p_tenant
               AND seq IS NOT NULL
             ORDER BY seq LOOP
        v_expect := v_expect + 1;
        IF r.seq <> v_expect OR COALESCE(r.prev_hash, '') <> v_prev THEN
            RETURN QUERY SELECT false, v_count, r.seq, 'chain link broken (seq or prev_hash mismatch)'::text; RETURN;
        END IF;
        IF r.hash_version >= 2 THEN
            v_calc := audit_hash(audit_canon_v2(r));
        ELSE
            v_calc := audit_hash(audit_canon(r.seq, r.prev_hash, r.memory_id, r.agent_id, r.tenant_id,
                r.mutation_type, r.source_type, r.source_id, r.old_confidence, r.new_confidence,
                r.reason, r.content_hash, r.actor_id, r.created_at));
        END IF;
        IF v_calc <> COALESCE(r.row_hash, '') THEN
            RETURN QUERY SELECT false, v_count, r.seq, 'row hash mismatch (row edited)'::text; RETURN;
        END IF;
        IF r.content_snapshot IS NOT NULL AND COALESCE(r.content_hash, '') <> ''
           AND audit_hash(r.content_snapshot) <> r.content_hash THEN
            RETURN QUERY SELECT false, v_count, r.seq, 'content_snapshot does not match sealed content_hash'::text; RETURN;
        END IF;
        v_prev := r.row_hash;
        v_count := v_count + 1;
    END LOOP;

    SELECT last_seq, last_hash INTO v_head_seq, v_head_hash FROM audit_chain_heads WHERE tenant_id = p_tenant;
    IF NOT FOUND THEN
        IF v_count > 0 THEN
            RETURN QUERY SELECT false, v_count, NULL::BIGINT, 'chain head row missing'::text; RETURN;
        END IF;
        RETURN QUERY SELECT true, v_count, NULL::BIGINT, NULL::text; RETURN;
    END IF;
    IF v_head_seq <> v_count OR COALESCE(v_head_hash, '') <> v_prev THEN
        RETURN QUERY SELECT false, v_count, NULL::BIGINT,
            format('head mismatch: head_seq=%s checked=%s (tail truncated or head edited)', v_head_seq, v_count)::text;
        RETURN;
    END IF;
    RETURN QUERY SELECT true, v_count, NULL::BIGINT, NULL::text;
END $$;

COMMIT;
