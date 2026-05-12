ALTER TABLE order_items DROP COLUMN IF EXISTS tax_amount;
ALTER TABLE order_items DROP COLUMN IF EXISTS tax_snapshot;

DROP TABLE IF EXISTS tax_configs;
DROP TYPE IF EXISTS tax_config_apply_to;
