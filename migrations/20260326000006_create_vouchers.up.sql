DO $$ BEGIN
    CREATE TYPE discount_type AS ENUM ('percentage', 'fixed_amount');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

CREATE TABLE IF NOT EXISTS vouchers (
    id               BIGSERIAL PRIMARY KEY,
    code             VARCHAR(50) UNIQUE NOT NULL,
    discount_type    discount_type NOT NULL,
    discount_value   NUMERIC(12,2) NOT NULL,
    min_order_value  NUMERIC(12,2) NOT NULL DEFAULT 0,
    max_discount_cap NUMERIC(12,2),
    valid_from       TIMESTAMPTZ NOT NULL,
    valid_until      TIMESTAMPTZ NOT NULL,
    usage_limit      INTEGER NOT NULL DEFAULT 1,
    usage_per_user   INTEGER NOT NULL DEFAULT 1,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS voucher_usages (
    id         BIGSERIAL PRIMARY KEY,
    voucher_id BIGINT NOT NULL REFERENCES vouchers(id),
    user_id    BIGINT NOT NULL REFERENCES users(id),
    order_id   UUID,
    used_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_voucher_usages_voucher_id ON voucher_usages(voucher_id);
CREATE INDEX IF NOT EXISTS idx_voucher_usages_user_id ON voucher_usages(user_id);
CREATE INDEX IF NOT EXISTS idx_vouchers_code ON vouchers(code) WHERE is_active = TRUE;
