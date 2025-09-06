#!/bin/bash
set -e

# keycloak variables
source .env

# Configuration
API_URL="http://localhost:9999"
KEYCLOAK_URL=$KEYCLOAK_SERVER_URL
REALM_NAME=$KEYCLOAK_REALM
CLIENT_ID=$KEYCLOAK_CLIENT_ID
CLIENT_SECRET=$KEYCLOAK_CLIENT_SECRET
KEYCLOAK_USERNAME="user1"
KEYCLOAK_PASSWORD="user1"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Testing Keycloak Integration${NC}"
echo "API URL: $API_URL"
echo "Keycloak URL: $KEYCLOAK_URL"
echo "Realm: $REALM_NAME"
echo "Client ID: $CLIENT_ID"
echo "Username: $KEYCLOAK_USERNAME"
echo

# Test 1: Get Keycloak token
echo -e "${YELLOW}Test 1: Get Keycloak token${NC}"
echo "Attempting to get token from Keycloak..."

TOKEN_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/token_output.txt \
  -X POST \
  -d "client_id=$CLIENT_ID" \
  -d "client_secret=$CLIENT_SECRET" \
  -d "grant_type=password" \
  -d "username=$KEYCLOAK_USERNAME" \
  -d "password=$KEYCLOAK_PASSWORD" \
  "$KEYCLOAK_URL/realms/$REALM_NAME/protocol/openid-connect/token")

if [ "$TOKEN_RESPONSE" -eq 200 ]; then
  echo -e "${GREEN}Keycloak token obtained successfully.${NC}"
  ACCESS_TOKEN=$(cat /tmp/token_output.txt | jq -r '.access_token')
  echo "Access token: ${ACCESS_TOKEN:0:20}..."
  
  # Test 2: Use Keycloak token for authentication
  echo -e "\n${YELLOW}Test 2: Use Keycloak token for authentication${NC}"
  KC_AUTH_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/kc_auth_output.txt \
    -H "Authorization: Bearer $ACCESS_TOKEN" \
    "$API_URL/health")
  
  if [ "$KC_AUTH_RESPONSE" -eq 200 ]; then
    echo -e "${GREEN}Keycloak authentication successful.${NC}"
    echo "Response body:"
    cat /tmp/kc_auth_output.txt
    
    # Test 3: Get user info from Keycloak
    echo -e "\n${YELLOW}Test 3: Get user info from Keycloak${NC}"
    KC_USER_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/kc_user_output.txt \
      -H "Authorization: Bearer $ACCESS_TOKEN" \
      "$API_URL/auth/me")
    
    if [ "$KC_USER_RESPONSE" -eq 200 ]; then
      echo -e "${GREEN}User info retrieved successfully.${NC}"
      echo "Response body:"
      cat /tmp/kc_user_output.txt | jq '.'
    else
      echo -e "${RED}Failed to retrieve user info. HTTP response code: $KC_USER_RESPONSE${NC}"
      echo "Response body:"
      cat /tmp/kc_user_output.txt
    fi
    
    # Test 4: Create API key with Keycloak token
    echo -e "\n${YELLOW}Test 4: Create API key with Keycloak token${NC}"
    KC_API_KEY_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/kc_api_key_output.txt \
      -X POST \
      -H "Authorization: Bearer $ACCESS_TOKEN" \
      -H "Content-Type: application/json" \
      -d '{"name": "Test API Key from Keycloak"}' \
      "$API_URL/auth/api-keys")
    
    if [ "$KC_API_KEY_RESPONSE" -eq 201 ]; then
      echo -e "${GREEN}API key created successfully with Keycloak token.${NC}"
      API_KEY=$(cat /tmp/kc_api_key_output.txt | jq -r '.value')
      echo "API Key: $API_KEY"
      
      # Test 5: List API keys with Keycloak token
      echo -e "\n${YELLOW}Test 5: List API keys with Keycloak token${NC}"
      KC_LIST_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/kc_list_output.txt \
        -H "Authorization: Bearer $ACCESS_TOKEN" \
        "$API_URL/auth/api-keys")
      
      if [ "$KC_LIST_RESPONSE" -eq 200 ]; then
        echo -e "${GREEN}API keys listed successfully with Keycloak token.${NC}"
        echo "Response body:"
        cat /tmp/kc_list_output.txt | jq '.'
      else
        echo -e "${RED}Failed to list API keys with Keycloak token. HTTP response code: $KC_LIST_RESPONSE${NC}"
        echo "Response body:"
        cat /tmp/kc_list_output.txt
      fi
    else
      echo -e "${RED}Failed to create API key with Keycloak token. HTTP response code: $KC_API_KEY_RESPONSE${NC}"
      echo "Response body:"
      cat /tmp/kc_api_key_output.txt
    fi
  else
    echo -e "${RED}Keycloak authentication failed. HTTP response code: $KC_AUTH_RESPONSE${NC}"
    echo "Response body:"
    cat /tmp/kc_auth_output.txt
  fi
else
  echo -e "${RED}Failed to get Keycloak token. HTTP response code: $TOKEN_RESPONSE${NC}"
  echo "Response body:"
  cat /tmp/token_output.txt
fi

# Clean up temporary files
rm -f /tmp/token_output.txt /tmp/kc_auth_output.txt /tmp/kc_user_output.txt /tmp/kc_api_key_output.txt /tmp/kc_list_output.txt

echo -e "\n${GREEN}Keycloak integration testing completed.${NC}"
