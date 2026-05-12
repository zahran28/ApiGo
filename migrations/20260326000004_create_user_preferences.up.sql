CREATE TABLE IF NOT EXISTS user_preferences (
    user_id     BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    currency    VARCHAR(3)  NOT NULL DEFAULT 'IDR',
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS fx_rates (
    from_currency VARCHAR(3) NOT NULL,
    to_currency   VARCHAR(3) NOT NULL,
    rate          NUMERIC(18,6) NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (from_currency, to_currency)
);

-- Seed default exchange rates
INSERT INTO fx_rates (from_currency, to_currency, rate) VALUES
    ('USD', 'IDR', 16300.000000),
    ('IDR', 'USD', 0.000061)
ON CONFLICT DO NOTHING;
