#!/bin/bash
set -e

# Configuration
API_URL="http://localhost:9999"
KEYCLOAK_URL="http://localhost:8080"
REALM_NAME="raging-racoons"
CLIENT_ID="api-client"
CLIENT_SECRET="your-client-secret"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Testing Authentication System${NC}"
echo "API URL: $API_URL"
echo "Keycloak URL: $KEYCLOAK_URL"
echo

# Test 1: Register a new user
echo -e "${YELLOW}Test 1: Register a new user${NC}"
REGISTER_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/register_output.txt \
  -X POST \
  -H "Content-Type: application/json" \
  -d '{"username": "testuser", "email": "test@example.com", "password": "password123"}' \
  "$API_URL/auth/register")

if [ "$REGISTER_RESPONSE" -eq 201 ]; then
  echo -e "${GREEN}User registration successful.${NC}"
  USER_ID=$(cat /tmp/register_output.txt | jq -r '.id')
  echo "User ID: $USER_ID"
else
  echo -e "${RED}User registration failed. HTTP response code: $REGISTER_RESPONSE${NC}"
  echo "Response body:"
  cat /tmp/register_output.txt
fi

# Test 2: Create an API key
echo -e "\n${YELLOW}Test 2: Create an API key${NC}"
API_KEY_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/api_key_output.txt \
  -X POST \
  -H "Content-Type: application/json" \
  -d '{"name": "Test API Key"}' \
  "$API_URL/auth/api-keys")

if [ "$API_KEY_RESPONSE" -eq 201 ]; then
  echo -e "${GREEN}API key creation successful.${NC}"
  API_KEY=$(cat /tmp/api_key_output.txt | jq -r '.value')
  echo "API Key: $API_KEY"
else
  echo -e "${RED}API key creation failed. HTTP response code: $API_KEY_RESPONSE${NC}"
  echo "Response body:"
  cat /tmp/api_key_output.txt
  
  # Try with authentication
  echo -e "\n${YELLOW}Trying with basic authentication...${NC}"
  API_KEY_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/api_key_output.txt \
    -X POST \
    -u "testuser:password123" \
    -H "Content-Type: application/json" \
    -d '{"name": "Test API Key"}' \
    "$API_URL/auth/api-keys")
  
  if [ "$API_KEY_RESPONSE" -eq 201 ]; then
    echo -e "${GREEN}API key creation successful with basic auth.${NC}"
    API_KEY=$(cat /tmp/api_key_output.txt | jq -r '.value')
    echo "API Key: $API_KEY"
  else
    echo -e "${RED}API key creation failed with basic auth. HTTP response code: $API_KEY_RESPONSE${NC}"
    echo "Response body:"
    cat /tmp/api_key_output.txt
    API_KEY="test-api-key" # Fallback to default test key
  fi
fi

# Test 3: Test API key authentication
echo -e "\n${YELLOW}Test 3: Test API key authentication${NC}"
HEALTH_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/health_output.txt \
  -H "X-API-Key: $API_KEY" \
  "$API_URL/health")

if [ "$HEALTH_RESPONSE" -eq 200 ]; then
  echo -e "${GREEN}API key authentication successful.${NC}"
  echo "Response body:"
  cat /tmp/health_output.txt
else
  echo -e "${RED}API key authentication failed. HTTP response code: $HEALTH_RESPONSE${NC}"
  echo "Response body:"
  cat /tmp/health_output.txt
fi

# Test 4: List API keys
echo -e "\n${YELLOW}Test 4: List API keys${NC}"
LIST_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/list_output.txt \
  -H "X-API-Key: $API_KEY" \
  "$API_URL/auth/api-keys")

if [ "$LIST_RESPONSE" -eq 200 ]; then
  echo -e "${GREEN}API key listing successful.${NC}"
  echo "Response body:"
  cat /tmp/list_output.txt | jq '.'
else
  echo -e "${RED}API key listing failed. HTTP response code: $LIST_RESPONSE${NC}"
  echo "Response body:"
  cat /tmp/list_output.txt
fi

# Test 5: Get Keycloak token (if Keycloak is enabled)
echo -e "\n${YELLOW}Test 5: Get Keycloak token${NC}"
echo "Note: This test will only work if Keycloak is running and configured."
echo "Attempting to get token from Keycloak..."

TOKEN_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/token_output.txt \
  -X POST \
  -d "client_id=$CLIENT_ID" \
  -d "client_secret=$CLIENT_SECRET" \
  -d "grant_type=password" \
  -d "username=user1" \
  -d "password=user1" \
  "$KEYCLOAK_URL/realms/$REALM_NAME/protocol/openid-connect/token")

if [ "$TOKEN_RESPONSE" -eq 200 ]; then
  echo -e "${GREEN}Keycloak token obtained successfully.${NC}"
  ACCESS_TOKEN=$(cat /tmp/token_output.txt | jq -r '.access_token')
  echo "Access token: ${ACCESS_TOKEN:0:20}..."
  
  # Test 6: Use Keycloak token for authentication
  echo -e "\n${YELLOW}Test 6: Use Keycloak token for authentication${NC}"
  KC_AUTH_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/kc_auth_output.txt \
    -H "Authorization: Bearer $ACCESS_TOKEN" \
    "$API_URL/health")
  
  if [ "$KC_AUTH_RESPONSE" -eq 200 ]; then
    echo -e "${GREEN}Keycloak authentication successful.${NC}"
    echo "Response body:"
    cat /tmp/kc_auth_output.txt
  else
    echo -e "${RED}Keycloak authentication failed. HTTP response code: $KC_AUTH_RESPONSE${NC}"
    echo "Response body:"
    cat /tmp/kc_auth_output.txt
  fi
else
  echo -e "${RED}Failed to get Keycloak token. HTTP response code: $TOKEN_RESPONSE${NC}"
  echo "Response body:"
  cat /tmp/token_output.txt
  echo -e "${YELLOW}Skipping Keycloak authentication test.${NC}"
fi

# Clean up temporary files
rm -f /tmp/register_output.txt /tmp/api_key_output.txt /tmp/health_output.txt /tmp/list_output.txt /tmp/token_output.txt /tmp/kc_auth_output.txt

echo -e "\n${GREEN}Authentication system testing completed.${NC}"
