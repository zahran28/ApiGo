-- Revert: change order_id back to UUID (original, broken type)
ALTER TABLE voucher_usages
    ALTER COLUMN order_id TYPE UUID USING NULL;
