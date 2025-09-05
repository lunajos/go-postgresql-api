# Database Setup Guide

This document provides step-by-step instructions for setting up the PostgreSQL database for the Raging Racoons API.

## Local PostgreSQL Setup

### 1. Install PostgreSQL

If you don't have PostgreSQL installed, follow these instructions:

#### Ubuntu/Debian
```bash
sudo apt update
sudo apt install postgresql postgresql-contrib
```

#### macOS (using Homebrew)
```bash
brew install postgresql
brew services start postgresql
```

#### Windows
Download and install from [PostgreSQL official website](https://www.postgresql.org/download/windows/)

### 2. Create Database and User

Connect to PostgreSQL as the postgres user:

```bash
sudo -u postgres psql
```

Then run the following SQL commands to create the database and user:

```sql
-- Create a new user for the application
CREATE USER api_user WITH PASSWORD 'secure_password';

-- Create a new database
CREATE DATABASE api_db;

-- Grant privileges to the user on the database
GRANT ALL PRIVILEGES ON DATABASE api_db TO api_user;

-- Connect to the new database
\c api_db

-- Enable required extensions if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
```

### 3. Configure Connection

Update your `.env` file with the database connection details:

```
DB_HOST=localhost
DB_PORT=5432
DB_USER=api_user
DB_PASSWORD=secure_password
DB_NAME=api_db
DB_SSLMODE=disable
```

## Using Docker (Recommended for Development)

If you're using Docker for development (recommended), the database will be automatically set up when you run:

```bash
docker-compose up -d
```

The default credentials in the docker-compose setup are:
- Host: postgres (or localhost if connecting from outside the Docker network)
- Port: 5432
- User: postgres
- Password: postgres
- Database: postgres

## Database Migrations

The application will automatically run migrations on startup. The migrations are located in the `migrations` directory.

If you need to run migrations manually, you can use the golang-migrate CLI:

```bash
# Install golang-migrate CLI
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
migrate -path ./migrations -database "postgresql://api_user:secure_password@localhost:5432/api_db?sslmode=disable" up
```

## Troubleshooting

### Connection Issues

If you encounter connection issues, check the following:

1. Ensure PostgreSQL is running:
   ```bash
   sudo systemctl status postgresql
   ```

2. Check PostgreSQL configuration in `pg_hba.conf` to allow connections:
   ```bash
   sudo nano /etc/postgresql/[version]/main/pg_hba.conf
   ```

3. Verify the database exists and the user has proper permissions:
   ```bash
   sudo -u postgres psql -c "\l"
   sudo -u postgres psql -c "\du"
   ```

### Password Authentication Failed

If you see "password authentication failed for user", ensure:

1. The password in your `.env` file matches the one you set for the database user
2. The user exists in PostgreSQL
3. The user has the correct permissions
