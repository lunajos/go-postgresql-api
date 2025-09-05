#!/bin/bash

# Database setup script for Raging Racoons API
# This script creates the necessary database and users for the API

set -e

# Default values
DB_HOST="localhost"
DB_PORT="5432"
DB_USER="postgres"
DB_PASSWORD="postgres"
DB_NAME="api_db"
APP_USER="api_user"
APP_PASSWORD="secure_password"

# Display banner
echo "======================================================"
echo "Raging Racoons API - Database Setup Script"
echo "======================================================"

# Parse command line arguments
while [[ $# -gt 0 ]]; do
  case $1 in
    --host=*)
      DB_HOST="${1#*=}"
      shift
      ;;
    --port=*)
      DB_PORT="${1#*=}"
      shift
      ;;
    --user=*)
      DB_USER="${1#*=}"
      shift
      ;;
    --password=*)
      DB_PASSWORD="${1#*=}"
      shift
      ;;
    --db-name=*)
      DB_NAME="${1#*=}"
      shift
      ;;
    --app-user=*)
      APP_USER="${1#*=}"
      shift
      ;;
    --app-password=*)
      APP_PASSWORD="${1#*=}"
      shift
      ;;
    --help)
      echo "Usage: $0 [options]"
      echo "Options:"
      echo "  --host=HOST            PostgreSQL host (default: localhost)"
      echo "  --port=PORT            PostgreSQL port (default: 5432)"
      echo "  --user=USER            PostgreSQL admin user (default: postgres)"
      echo "  --password=PASSWORD    PostgreSQL admin password (default: postgres)"
      echo "  --db-name=NAME         Database name to create (default: api_db)"
      echo "  --app-user=USER        Application user to create (default: api_user)"
      echo "  --app-password=PASS    Application user password (default: secure_password)"
      echo "  --help                 Display this help message"
      exit 0
      ;;
    *)
      echo "Unknown option: $1"
      echo "Use --help for usage information"
      exit 1
      ;;
  esac
done

echo "Using the following configuration:"
echo "  PostgreSQL Host: $DB_HOST"
echo "  PostgreSQL Port: $DB_PORT"
echo "  PostgreSQL Admin User: $DB_USER"
echo "  Database Name: $DB_NAME"
echo "  Application User: $APP_USER"
echo ""

# Check if psql is available
if ! command -v psql &> /dev/null; then
    echo "Error: PostgreSQL client (psql) is not installed or not in PATH"
    echo "Please install PostgreSQL client tools and try again"
    exit 1
fi

# Create SQL script
SQL_SCRIPT=$(cat <<EOF
-- Create database if it doesn't exist
SELECT 'CREATE DATABASE $DB_NAME' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = '$DB_NAME');
\gexec

-- Connect to the database
\c $DB_NAME

-- Create application user if it doesn't exist
DO \$\$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = '$APP_USER') THEN
        CREATE USER $APP_USER WITH PASSWORD '$APP_PASSWORD';
    ELSE
        ALTER USER $APP_USER WITH PASSWORD '$APP_PASSWORD';
    END IF;
END
\$\$;

-- Grant privileges to the application user
GRANT ALL PRIVILEGES ON DATABASE $DB_NAME TO $APP_USER;
GRANT ALL ON SCHEMA public TO $APP_USER;
GRANT ALL ON ALL TABLES IN SCHEMA public TO $APP_USER;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO $APP_USER;
GRANT ALL ON ALL FUNCTIONS IN SCHEMA public TO $APP_USER;

-- Set default privileges for future objects
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO $APP_USER;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO $APP_USER;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON FUNCTIONS TO $APP_USER;

-- Create items table if it doesn't exist
CREATE TABLE IF NOT EXISTS items (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL
);

-- Confirm completion
SELECT 'Database setup completed successfully!' AS result;
EOF
)

echo "Connecting to PostgreSQL and setting up the database..."

# Execute the SQL script
export PGPASSWORD="$DB_PASSWORD"
echo "$SQL_SCRIPT" | psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -w postgres

# Check if the command was successful
if [ $? -eq 0 ]; then
    echo "======================================================"
    echo "Database setup completed successfully!"
    echo ""
    echo "Database: $DB_NAME"
    echo "Application User: $APP_USER"
    echo ""
    echo "Update your .env file with these credentials:"
    echo "DB_HOST=$DB_HOST"
    echo "DB_PORT=$DB_PORT"
    echo "DB_USER=$APP_USER"
    echo "DB_PASSWORD=$APP_PASSWORD"
    echo "DB_NAME=$DB_NAME"
    echo "DB_SSLMODE=disable"
    echo "======================================================"
else
    echo "Error: Database setup failed"
    exit 1
fi
