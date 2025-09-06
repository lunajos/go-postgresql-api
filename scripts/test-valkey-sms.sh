#!/bin/bash
set -e

# Create bin directory if it doesn't exist
mkdir -p /data/Projects/raging-racoons/proof-of-concept/bin

# Set environment variables for testing
export VALKEY_HOST="localhost"
export VALKEY_PORT="6379"
export VALKEY_PASSWORD="devpass"
export VALKEY_DB="0"

# Skip database for testing
export DB_SKIP="true"

# Set SMS queue configuration
export SMS_MAX_SEND_RATE="10"
export SMS_BURST_SIZE="50"
export SMS_RETRY_DELAY="5"
export SMS_MAX_RETRIES="3"

# Build the test application
echo "Building test application..."
cd /data/Projects/raging-racoons/proof-of-concept
go build -o ./bin/sms-test ./cmd/sms/main.go

# Check if build was successful
if [ $? -ne 0 ]; then
    echo "Build failed!"
    exit 1
fi

# Make the binary executable
chmod +x ./bin/sms-test

# Run the test application
echo "Running test application..."
./bin/sms-test
