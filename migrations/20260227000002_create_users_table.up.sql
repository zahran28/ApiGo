-- Tabel Users
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255),
    role user_role NOT NULL DEFAULT 'customer',
    google_id VARCHAR(255) UNIQUE,
    facebook_id VARCHAR(255) UNIQUE,
    auth_provider auth_provider_type NOT NULL DEFAULT 'local',
    avatar_url TEXT,
    email_verified BOOLEAN DEFAULT FALSE,
    otp_code VARCHAR(10),
    otp_expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Index buat email
CREATE INDEX idx_users_email ON users(email);

-- Trigger buat updated_at
CREATE TRIGGER trigger_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- Tabel Session untuk Refresh Token
CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    refresh_token TEXT NOT NULL,
    user_agent TEXT,
    ip_address VARCHAR(45),
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert Dummy Data Admin (password: password123)
INSERT INTO users (name, email, password, role, is_active) 
VALUES (
    'Zahran Admin', 
    'admin@zaza.com', 
    '$2a$10$3wRaKZqS1URVbeaCyW8L6OKvwSZzH8BeGVAghV.0peOI0oldbwZzq', 
    'admin', 
    true
);
