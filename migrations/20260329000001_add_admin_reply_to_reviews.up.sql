-- Add admin reply fields to reviews table
ALTER TABLE reviews 
    ADD COLUMN IF NOT EXISTS admin_reply TEXT,
    ADD COLUMN IF NOT EXISTS replied_at TIMESTAMPTZ;

-- Add index for efficient filtering of unreplied reviews
CREATE INDEX IF NOT EXISTS idx_reviews_admin_reply ON reviews (admin_reply) WHERE admin_reply IS NULL;
