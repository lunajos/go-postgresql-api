#!/bin/bash
set -e

# Configuration
DB_CONTAINER_NAME="raging-racoons-postgres"
DB_PORT=5432
DB_USER="postgres"
DB_PASSWORD="postgres"
DB_NAME="postgres"

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "Docker is not installed. Please install Docker first."
    exit 1
fi

# Check if the container is already running
if docker ps | grep -q $DB_CONTAINER_NAME; then
    echo "Database container is already running."
else
    # Check if the container exists but is not running
    if docker ps -a | grep -q $DB_CONTAINER_NAME; then
        echo "Starting existing database container..."
        docker start $DB_CONTAINER_NAME
    else
        echo "Creating and starting new database container..."
        docker run --name $DB_CONTAINER_NAME \
            -e POSTGRES_USER=$DB_USER \
            -e POSTGRES_PASSWORD=$DB_PASSWORD \
            -e POSTGRES_DB=$DB_NAME \
            -p $DB_PORT:5432 \
            -d postgres:14
    fi
fi

# Wait for PostgreSQL to be ready
echo "Waiting for PostgreSQL to be ready..."
for i in {1..30}; do
    if docker exec $DB_CONTAINER_NAME pg_isready -U $DB_USER > /dev/null 2>&1; then
        echo "PostgreSQL is ready!"
        break
    fi
    echo "Waiting for PostgreSQL to start... ($i/30)"
    sleep 1
done

# Check if PostgreSQL is ready
if ! docker exec $DB_CONTAINER_NAME pg_isready -U $DB_USER > /dev/null 2>&1; then
    echo "PostgreSQL failed to start within the timeout period."
    exit 1
fi

# Create .env file for the application
echo "Creating .env file..."
cat > ../.env << EOF
# Server configuration
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
SERVER_READ_TIMEOUT=5s
SERVER_WRITE_TIMEOUT=10s
SERVER_IDLE_TIMEOUT=120s

# Database configuration
DB_HOST=localhost
DB_PORT=$DB_PORT
DB_USER=$DB_USER
DB_PASSWORD=$DB_PASSWORD
DB_NAME=$DB_NAME
DB_SSLMODE=disable

# Run migrations on startup
RUN_MIGRATIONS=true
EOF

echo "Database setup complete!"
echo "You can now run the application with: go run cmd/api/main.go"
