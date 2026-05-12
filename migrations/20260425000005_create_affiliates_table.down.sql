-- DOWN Migration
DROP TABLE IF EXISTS affiliate_payouts;
DROP TABLE IF EXISTS affiliate_referrals;
DROP TABLE IF EXISTS affiliates;
ALTER TABLE orders DROP COLUMN IF EXISTS affiliate_code;
