-- Revert changes to users table
DROP INDEX IF EXISTS idx_users_keycloak_id;
ALTER TABLE users DROP COLUMN IF EXISTS auth_type;
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_keycloak_id_key;
ALTER TABLE users DROP COLUMN IF EXISTS keycloak_id;

-- Make password_hash required again
ALTER TABLE users ALTER COLUMN password_hash SET NOT NULL;
