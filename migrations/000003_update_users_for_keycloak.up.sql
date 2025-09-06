-- Update users table to work with Keycloak
DO $$
BEGIN
    -- Add keycloak_id column if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'users' AND column_name = 'keycloak_id') THEN
        ALTER TABLE users ADD COLUMN keycloak_id VARCHAR(255);
    END IF;
    
    -- Add unique constraint if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'users_keycloak_id_key') THEN
        ALTER TABLE users ADD CONSTRAINT users_keycloak_id_key UNIQUE (keycloak_id);
    END IF;
    
    -- Make password_hash nullable since Keycloak will handle passwords
    ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;
    
    -- Add auth_type column if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'users' AND column_name = 'auth_type') THEN
        ALTER TABLE users ADD COLUMN auth_type VARCHAR(50) DEFAULT 'local';
    END IF;
    
    -- Add index for faster lookups by keycloak_id if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_users_keycloak_id') THEN
        CREATE INDEX idx_users_keycloak_id ON users(keycloak_id);
    END IF;
END
$$;

-- Add comments for clarity
COMMENT ON COLUMN users.keycloak_id IS 'Keycloak user ID for SSO authentication';
COMMENT ON COLUMN users.auth_type IS 'Authentication type: local, keycloak, etc.';
