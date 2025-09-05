#!/bin/bash

# Script to set up proper database permissions for migrations
# This should be run before starting the API service

set -e

# Default values
DB_HOST="localhost"
DB_PORT="5432"
DB_USER="postgres"
DB_PASSWORD="postgres"
DB_NAME="postgres"

# Display banner
echo "======================================================"
echo "Setting up database permissions for migrations"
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
    --help)
      echo "Usage: $0 [options]"
      echo "Options:"
      echo "  --host=HOST            PostgreSQL host (default: localhost)"
      echo "  --port=PORT            PostgreSQL port (default: 5432)"
      echo "  --user=USER            PostgreSQL admin user (default: postgres)"
      echo "  --password=PASSWORD    PostgreSQL admin password (default: postgres)"
      echo "  --db-name=NAME         Database name (default: postgres)"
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
echo ""

# Check if psql is available
if ! command -v psql &> /dev/null; then
    echo "Error: PostgreSQL client (psql) is not installed or not in PATH"
    echo "Please install PostgreSQL client tools and try again"
    exit 1
fi

echo "Connecting to PostgreSQL and setting up permissions..."

# Execute the SQL script
export PGPASSWORD="$DB_PASSWORD"
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$(dirname "$0")/init-permissions.sql"

# Check if the command was successful
if [ $? -eq 0 ]; then
    echo "======================================================"
    echo "Database permissions setup completed successfully!"
    echo ""
    echo "You can now run the API with:"
    echo "go run cmd/api/main.go"
    echo ""
    echo "Or using Docker Compose:"
    echo "docker-compose up -d"
    echo "======================================================"
else
    echo "Error: Database permissions setup failed"
    exit 1
fi
