#!/bin/bash

# Reset script for PostgreSQL Docker environment
# This script stops Docker containers, removes the temporary PostgreSQL data directory,
# and restarts the environment with a clean database

set -e

# Display banner
echo "======================================================"
echo "Resetting PostgreSQL Docker Environment"
echo "======================================================"

# Stop running containers
echo "Stopping Docker containers..."
docker-compose down

# Remove temporary PostgreSQL data
echo "Removing temporary PostgreSQL data directory..."
sudo rm -rf /tmp/postgres_data
mkdir -p /tmp/postgres_data
chmod 700 /tmp/postgres_data

# Start containers with clean environment
echo "Starting Docker containers with clean environment..."
docker-compose up -d

echo "======================================================"
echo "Reset complete! PostgreSQL has been reset to a clean state."
echo "======================================================"
