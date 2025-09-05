-- Script to initialize proper permissions for database migrations
-- Run this script as a database superuser (postgres) before starting the API

-- Ensure the database exists
-- SELECT 'CREATE DATABASE postgres' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'postgres');

-- Connect to the database
\c postgres

-- Create application user if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'api_user') THEN
        CREATE USER api_user WITH PASSWORD 'secure_password';
    END IF;
END
$$;

-- Grant necessary permissions for migrations
GRANT ALL PRIVILEGES ON DATABASE postgres TO api_user;
GRANT ALL PRIVILEGES ON SCHEMA public TO api_user;
ALTER USER api_user WITH CREATEDB;

-- This is critical for migrations to work
ALTER SCHEMA public OWNER TO api_user;

-- Grant permissions on all existing tables
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO api_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO api_user;
GRANT ALL PRIVILEGES ON ALL FUNCTIONS IN SCHEMA public TO api_user;

-- Set default privileges for future objects
ALTER DEFAULT PRIVILEGES IN SCHEMA public 
GRANT ALL ON TABLES TO api_user;

ALTER DEFAULT PRIVILEGES IN SCHEMA public 
GRANT ALL ON SEQUENCES TO api_user;

ALTER DEFAULT PRIVILEGES IN SCHEMA public 
GRANT ALL ON FUNCTIONS TO api_user;

-- Confirm completion
SELECT 'Database permissions setup completed successfully!' AS result;
