CREATE TYPE tax_config_apply_to AS ENUM('all', 'category', 'product');

CREATE TABLE tax_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    rate DECIMAL(5,4) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    apply_to tax_config_apply_to NOT NULL DEFAULT 'all',
    category_ids JSONB,
    product_ids JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

ALTER TABLE order_items ADD COLUMN tax_amount DECIMAL(10,2) DEFAULT 0;
ALTER TABLE order_items ADD COLUMN tax_snapshot JSONB;

-- In order to ensure existing items have a valid json array for snapshot
UPDATE order_items SET tax_snapshot = '[]'::jsonb WHERE tax_snapshot IS NULL;
