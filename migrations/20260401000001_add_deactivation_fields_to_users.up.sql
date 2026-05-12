ALTER TABLE users ADD COLUMN deactivation_reason TEXT;
ALTER TABLE users ADD COLUMN deactivated_by BIGINT REFERENCES users(id);
