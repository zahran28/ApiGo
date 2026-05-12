-- Rollback admin reply fields
ALTER TABLE reviews 
    DROP COLUMN IF EXISTS admin_reply,
    DROP COLUMN IF EXISTS replied_at;

DROP INDEX IF EXISTS idx_reviews_admin_reply;
