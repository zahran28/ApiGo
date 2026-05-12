-- Fix: voucher_usages.order_id was UUID but orders.id is BIGINT
-- This caused silent insert failures when recording voucher usage during checkout

ALTER TABLE voucher_usages
    ALTER COLUMN order_id TYPE BIGINT USING NULL;
