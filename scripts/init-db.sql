-- Database initialization script for Docker
-- This script will be executed when the PostgreSQL container starts for the first time

-- Create application database if it doesn't exist
-- Note: When running in Docker, we're already connected to the postgres database
-- specified in the POSTGRES_DB environment variable

-- Create application user
CREATE USER api_user WITH PASSWORD 'secure_password';

-- Grant necessary privileges
GRANT ALL PRIVILEGES ON DATABASE postgres TO api_user;

-- Grant schema privileges
GRANT ALL ON SCHEMA public TO api_user;
GRANT ALL ON ALL TABLES IN SCHEMA public TO api_user;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO api_user;
GRANT ALL ON ALL FUNCTIONS IN SCHEMA public TO api_user;

-- These permissions are critical for migrations to work
ALTER SCHEMA public OWNER TO api_user;
ALTER USER api_user WITH CREATEDB;

-- Set default privileges for future tables, sequences, and functions
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO api_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO api_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON FUNCTIONS TO api_user;

-- Create items table if it doesn't exist
CREATE TABLE IF NOT EXISTS items (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL
);

-- Add some sample data (optional)
INSERT INTO items (name, created_at) VALUES 
    ('Sample Item 1', NOW()),
    ('Sample Item 2', NOW())
ON CONFLICT DO NOTHING;
