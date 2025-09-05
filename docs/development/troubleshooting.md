# Troubleshooting Guide

This guide provides solutions for common issues you might encounter when setting up, running, or developing with the Raging Racoons API.

## Table of Contents

1. [Database Connection Issues](#database-connection-issues)
2. [API Server Issues](#api-server-issues)
3. [Docker Issues](#docker-issues)
4. [Migration Issues](#migration-issues)
5. [Common Error Messages](#common-error-messages)

## Database Connection Issues

### "Failed to connect to database: failed to ping database"

This error occurs when the API server cannot establish a connection to the PostgreSQL database.

**Possible causes and solutions:**

1. **PostgreSQL is not running**
   
   Check if PostgreSQL is running:
   ```bash
   # For systemd-based systems
   sudo systemctl status postgresql
   
   # For Docker setup
   docker-compose ps postgres
   ```
   
   Start PostgreSQL if it's not running:
   ```bash
   # For systemd-based systems
   sudo systemctl start postgresql
   
   # For Docker setup
   docker-compose up -d postgres
   ```

2. **Incorrect database credentials**
   
   Verify your database credentials in the `.env` file:
   ```
   DB_HOST=localhost  # Use 'postgres' if running with docker-compose
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=postgres
   DB_NAME=postgres
   ```

3. **PostgreSQL is not accepting connections**
   
   Check PostgreSQL's configuration:
   ```bash
   # Locate the pg_hba.conf file
   sudo find /etc/postgresql -name pg_hba.conf
   
   # Edit the file
   sudo nano /path/to/pg_hba.conf
   ```
   
   Ensure it has entries like:
   ```
   # IPv4 local connections:
   host    all             all             127.0.0.1/32            md5
   # IPv6 local connections:
   host    all             all             ::1/128                 md5
   ```

4. **Network connectivity issues**
   
   If using Docker, ensure the API container can reach the PostgreSQL container:
   ```bash
   # Get into the API container
   docker-compose exec api sh
   
   # Try to ping the PostgreSQL container
   ping postgres
   
   # Try to connect using psql
   psql -h postgres -U postgres
   ```

### "password authentication failed for user"

This error occurs when the provided password doesn't match the one set for the PostgreSQL user.

**Solutions:**

1. **Verify password in .env file**
   
   Ensure the password in your `.env` file matches the one set for the PostgreSQL user.

2. **Reset PostgreSQL user password**
   
   ```bash
   # Connect to PostgreSQL as the postgres user
   sudo -u postgres psql
   
   # Change the password
   ALTER USER postgres WITH PASSWORD 'new_password';
   
   # Or for a specific user
   ALTER USER api_user WITH PASSWORD 'new_password';
   
   # Exit
   \q
   ```

3. **For Docker setup, recreate the PostgreSQL container**
   
   ```bash
   docker-compose down -v  # This will remove volumes, including the database data
   docker-compose up -d
   ```

## API Server Issues

### "Server failed: address already in use"

This error occurs when the port the API server is trying to use is already in use by another process.

**Solutions:**

1. **Find and stop the process using the port**
   
   ```bash
   # Find the process using port 8080
   sudo lsof -i :8080
   
   # Kill the process
   sudo kill <PID>
   ```

2. **Change the port in your .env file**
   
   ```
   SERVER_PORT=8081  # Use a different port
   ```

### "Failed to run migrations"

**Solutions:**

1. **Check migration files**
   
   Ensure your migration files in the `migrations` directory are properly formatted and have the correct SQL syntax.

2. **Check database connection**
   
   Verify that your database connection is working correctly (see [Database Connection Issues](#database-connection-issues)).

3. **Manually run migrations**
   
   ```bash
   # Install golang-migrate
   go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
   
   # Run migrations
   migrate -path ./migrations -database "postgresql://postgres:postgres@localhost:5432/postgres?sslmode=disable" up
   ```

## Docker Issues

### "Cannot start service postgres: driver failed programming external connectivity"

This error typically occurs when there's a port conflict.

**Solutions:**

1. **Check if another PostgreSQL instance is running**
   
   ```bash
   sudo lsof -i :5432
   ```
   
   Stop the conflicting service:
   ```bash
   sudo systemctl stop postgresql
   ```

2. **Change the port mapping in docker-compose.yml**
   
   ```yaml
   postgres:
     ports:
       - "5433:5432"  # Map to a different host port
   ```

### "No such image: raging-racoons-api"

**Solution:**

Build the Docker image:
```bash
docker-compose build
```

## Migration Issues

### "dirty database version"

This error occurs when a migration failed and left the database in a "dirty" state.

**Solutions:**

1. **Force the migration version**
   
   ```bash
   # Install golang-migrate
   go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
   
   # Force the migration version (replace X with the version number)
   migrate -path ./migrations -database "postgresql://postgres:postgres@localhost:5432/postgres?sslmode=disable" force X
   ```

2. **Clean up and start over (development only)**
   
   ```bash
   # Connect to PostgreSQL
   psql -U postgres
   
   # Drop and recreate the database
   DROP DATABASE postgres;
   CREATE DATABASE postgres;
   
   # Exit
   \q
   ```

## Common Error Messages

### "invalid memory address or nil pointer dereference"

This error typically occurs when trying to use a nil pointer, often due to a failed initialization.

**Common causes and solutions:**

1. **Database connection failed**
   
   Check your database connection (see [Database Connection Issues](#database-connection-issues)).

2. **Configuration not loaded properly**
   
   Ensure your `.env` file exists and has all the required variables.

3. **Missing dependency**
   
   Ensure all dependencies are installed:
   ```bash
   go mod tidy
   ```

### "context deadline exceeded"

This error occurs when an operation takes too long to complete.

**Solutions:**

1. **Check database performance**
   
   Ensure your database is responsive:
   ```bash
   psql -U postgres -c "SELECT 1"
   ```

2. **Increase timeout settings**
   
   Adjust the timeout settings in your `.env` file:
   ```
   SERVER_READ_TIMEOUT=10s
   SERVER_WRITE_TIMEOUT=15s
   SERVER_IDLE_TIMEOUT=180s
   ```

## Getting Additional Help

If you're still experiencing issues after trying the solutions in this guide, please:

1. Check the application logs for more detailed error messages:
   ```bash
   # For local run
   go run cmd/api/main.go 2>&1 | tee app.log
   
   # For Docker setup
   docker-compose logs api
   ```

2. Open an issue in the project repository with:
   - A clear description of the problem
   - Steps to reproduce the issue
   - Relevant logs and error messages
   - Your environment details (OS, Go version, PostgreSQL version, etc.)
