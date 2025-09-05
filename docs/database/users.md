# Database User Management

This document provides instructions for setting up and managing database users for the Raging Racoons API.

## Creating Database Users

### Local PostgreSQL Setup

Connect to PostgreSQL as the postgres user:

```bash
sudo -u postgres psql
```

#### Create Application User

```sql
-- Create a new user for the application with password
CREATE USER api_user WITH PASSWORD 'secure_password';

-- Grant necessary privileges
GRANT ALL PRIVILEGES ON DATABASE api_db TO api_user;

-- Connect to the database
\c api_db

-- Grant schema privileges (after connecting to the database)
GRANT ALL ON SCHEMA public TO api_user;
GRANT ALL ON ALL TABLES IN SCHEMA public TO api_user;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO api_user;
GRANT ALL ON ALL FUNCTIONS IN SCHEMA public TO api_user;

-- Set default privileges for future tables, sequences, and functions
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO api_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO api_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON FUNCTIONS TO api_user;
```

#### Create Read-Only User (Optional)

For scenarios where you need a read-only user (e.g., reporting):

```sql
-- Create a read-only user
CREATE USER api_readonly WITH PASSWORD 'readonly_password';

-- Grant connect privilege on the database
GRANT CONNECT ON DATABASE api_db TO api_readonly;

-- Connect to the database
\c api_db

-- Grant usage on schema and select privileges on all tables
GRANT USAGE ON SCHEMA public TO api_readonly;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO api_readonly;
GRANT SELECT ON ALL SEQUENCES IN SCHEMA public TO api_readonly;

-- Set default privileges for future tables and sequences
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO api_readonly;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON SEQUENCES TO api_readonly;
```

## User Management Commands

### List All Users

```sql
SELECT usename, usesuper, usecreatedb FROM pg_catalog.pg_user;
```

### Change User Password

```sql
ALTER USER api_user WITH PASSWORD 'new_secure_password';
```

### Revoke Privileges

```sql
-- Revoke all privileges on a database
REVOKE ALL PRIVILEGES ON DATABASE api_db FROM api_user;

-- Revoke specific privileges
REVOKE CREATE ON SCHEMA public FROM api_user;
```

### Drop User

```sql
-- First revoke privileges and reassign owned objects if necessary
REASSIGN OWNED BY api_user TO postgres;
REVOKE ALL PRIVILEGES ON ALL TABLES IN SCHEMA public FROM api_user;
REVOKE ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public FROM api_user;
REVOKE ALL PRIVILEGES ON ALL FUNCTIONS IN SCHEMA public FROM api_user;
REVOKE ALL PRIVILEGES ON DATABASE api_db FROM api_user;

-- Then drop the user
DROP USER api_user;
```

## Docker PostgreSQL Setup

When using Docker, you can initialize users and databases when the container starts up by creating SQL scripts in the `/docker-entrypoint-initdb.d/` directory.

Create a file named `init-db.sql`:

```sql
-- Create application database
CREATE DATABASE api_db;

-- Create application user
CREATE USER api_user WITH PASSWORD 'secure_password';
GRANT ALL PRIVILEGES ON DATABASE api_db TO api_user;

-- Connect to the database and set up schema permissions
\c api_db

GRANT ALL ON SCHEMA public TO api_user;
GRANT ALL ON ALL TABLES IN SCHEMA public TO api_user;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO api_user;
GRANT ALL ON ALL FUNCTIONS IN SCHEMA public TO api_user;

-- Set default privileges
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO api_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO api_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON FUNCTIONS TO api_user;
```

Then mount this file in your docker-compose.yml:

```yaml
services:
  postgres:
    image: postgres:15-alpine
    volumes:
      - ./init-db.sql:/docker-entrypoint-initdb.d/init-db.sql
      - postgres_data:/var/lib/postgresql/data
    environment:
      - POSTGRES_PASSWORD=postgres
```

## Security Best Practices

1. **Use Strong Passwords**: Always use strong, unique passwords for database users.

2. **Principle of Least Privilege**: Grant only the permissions that are necessary for each user.

3. **Regular Password Rotation**: Change passwords regularly, especially in production environments.

4. **Separate Users for Different Environments**: Use different database users for development, testing, and production.

5. **Audit Database Access**: Regularly review who has access to your databases and what permissions they have.
