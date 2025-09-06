#!/bin/bash
set -e

# Configuration
KEYCLOAK_URL="http://localhost:8080"
ADMIN_USERNAME="admin"
ADMIN_PASSWORD="admin"
REALM_NAME="raging-racoons"
CLIENT_ID="api-client"
CLIENT_SECRET="your-client-secret"
REDIRECT_URI="http://localhost:9999/auth/callback"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Setting up Keycloak for Raging Racoons API${NC}"
echo "Keycloak URL: $KEYCLOAK_URL"
echo "Realm: $REALM_NAME"
echo "Client ID: $CLIENT_ID"
echo

# Get admin token
echo -e "${YELLOW}Getting admin token...${NC}"
ADMIN_TOKEN=$(curl -s \
  -d "client_id=admin-cli" \
  -d "username=$ADMIN_USERNAME" \
  -d "password=$ADMIN_PASSWORD" \
  -d "grant_type=password" \
  "$KEYCLOAK_URL/realms/master/protocol/openid-connect/token" | jq -r '.access_token')

if [ -z "$ADMIN_TOKEN" ] || [ "$ADMIN_TOKEN" == "null" ]; then
  echo -e "${RED}Failed to get admin token. Make sure Keycloak is running and credentials are correct.${NC}"
  exit 1
fi

echo -e "${GREEN}Admin token obtained successfully.${NC}"

# Create realm
echo -e "${YELLOW}Creating realm '$REALM_NAME'...${NC}"
REALM_RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -X POST \
  -d '{
    "realm": "'"$REALM_NAME"'",
    "enabled": true,
    "displayName": "Raging Racoons API",
    "accessTokenLifespan": 300,
    "ssoSessionIdleTimeout": 1800,
    "ssoSessionMaxLifespan": 36000,
    "offlineSessionIdleTimeout": 2592000
  }' \
  "$KEYCLOAK_URL/admin/realms")

if [ "$REALM_RESPONSE" -eq 201 ] || [ "$REALM_RESPONSE" -eq 409 ]; then
  if [ "$REALM_RESPONSE" -eq 201 ]; then
    echo -e "${GREEN}Realm created successfully.${NC}"
  else
    echo -e "${YELLOW}Realm already exists.${NC}"
  fi
else
  echo -e "${RED}Failed to create realm. HTTP response code: $REALM_RESPONSE${NC}"
  exit 1
fi

# Create client
echo -e "${YELLOW}Creating client '$CLIENT_ID'...${NC}"
CLIENT_RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -X POST \
  -d '{
    "clientId": "'"$CLIENT_ID"'",
    "name": "API Client",
    "description": "Client for Raging Racoons API",
    "enabled": true,
    "clientAuthenticatorType": "client-secret",
    "secret": "'"$CLIENT_SECRET"'",
    "redirectUris": ["'"$REDIRECT_URI"'"],
    "webOrigins": ["+"],
    "standardFlowEnabled": true,
    "implicitFlowEnabled": false,
    "directAccessGrantsEnabled": true,
    "serviceAccountsEnabled": true,
    "publicClient": false,
    "protocol": "openid-connect"
  }' \
  "$KEYCLOAK_URL/admin/realms/$REALM_NAME/clients")

if [ "$CLIENT_RESPONSE" -eq 201 ] || [ "$CLIENT_RESPONSE" -eq 409 ]; then
  if [ "$CLIENT_RESPONSE" -eq 201 ]; then
    echo -e "${GREEN}Client created successfully.${NC}"
  else
    echo -e "${YELLOW}Client already exists.${NC}"
  fi
else
  echo -e "${RED}Failed to create client. HTTP response code: $CLIENT_RESPONSE${NC}"
  exit 1
fi

# Create roles
echo -e "${YELLOW}Creating roles...${NC}"
for ROLE in "admin" "user" "api"; do
  ROLE_RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" \
    -H "Authorization: Bearer $ADMIN_TOKEN" \
    -H "Content-Type: application/json" \
    -X POST \
    -d '{
      "name": "'"$ROLE"'",
      "description": "'"$ROLE"' role"
    }' \
    "$KEYCLOAK_URL/admin/realms/$REALM_NAME/roles")

  if [ "$ROLE_RESPONSE" -eq 201 ] || [ "$ROLE_RESPONSE" -eq 409 ]; then
    if [ "$ROLE_RESPONSE" -eq 201 ]; then
      echo -e "${GREEN}Role '$ROLE' created successfully.${NC}"
    else
      echo -e "${YELLOW}Role '$ROLE' already exists.${NC}"
    fi
  else
    echo -e "${RED}Failed to create role '$ROLE'. HTTP response code: $ROLE_RESPONSE${NC}"
  fi
done

# Create test users
echo -e "${YELLOW}Creating test users...${NC}"
for USER_INFO in "admin:admin@example.com:password:admin" "user:user@example.com:password:user" "apiuser:api@example.com:password:api"; do
  IFS=':' read -r USERNAME EMAIL PASSWORD ROLE <<< "$USER_INFO"
  
  USER_RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" \
    -H "Authorization: Bearer $ADMIN_TOKEN" \
    -H "Content-Type: application/json" \
    -X POST \
    -d '{
      "username": "'"$USERNAME"'",
      "email": "'"$EMAIL"'",
      "enabled": true,
      "emailVerified": true,
      "credentials": [
        {
          "type": "password",
          "value": "'"$PASSWORD"'",
          "temporary": false
        }
      ]
    }' \
    "$KEYCLOAK_URL/admin/realms/$REALM_NAME/users")

  if [ "$USER_RESPONSE" -eq 201 ] || [ "$USER_RESPONSE" -eq 409 ]; then
    if [ "$USER_RESPONSE" -eq 201 ]; then
      echo -e "${GREEN}User '$USERNAME' created successfully.${NC}"
      
      # Get user ID
      USER_ID=$(curl -s \
        -H "Authorization: Bearer $ADMIN_TOKEN" \
        "$KEYCLOAK_URL/admin/realms/$REALM_NAME/users?username=$USERNAME" | jq -r '.[0].id')
      
      # Get role ID
      ROLE_ID=$(curl -s \
        -H "Authorization: Bearer $ADMIN_TOKEN" \
        "$KEYCLOAK_URL/admin/realms/$REALM_NAME/roles/$ROLE" | jq -r '.id')
      
      # Assign role to user
      ROLE_ASSIGN_RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" \
        -H "Authorization: Bearer $ADMIN_TOKEN" \
        -H "Content-Type: application/json" \
        -X POST \
        -d '[
          {
            "id": "'"$ROLE_ID"'",
            "name": "'"$ROLE"'"
          }
        ]' \
        "$KEYCLOAK_URL/admin/realms/$REALM_NAME/users/$USER_ID/role-mappings/realm")
      
      if [ "$ROLE_ASSIGN_RESPONSE" -eq 204 ]; then
        echo -e "${GREEN}Role '$ROLE' assigned to user '$USERNAME'.${NC}"
      else
        echo -e "${RED}Failed to assign role '$ROLE' to user '$USERNAME'. HTTP response code: $ROLE_ASSIGN_RESPONSE${NC}"
      fi
    else
      echo -e "${YELLOW}User '$USERNAME' already exists.${NC}"
    fi
  else
    echo -e "${RED}Failed to create user '$USERNAME'. HTTP response code: $USER_RESPONSE${NC}"
  fi
done

echo -e "${GREEN}Keycloak setup completed!${NC}"
echo
echo -e "${YELLOW}Keycloak Configuration Summary:${NC}"
echo "Keycloak URL: $KEYCLOAK_URL"
echo "Realm: $REALM_NAME"
echo "Client ID: $CLIENT_ID"
echo "Client Secret: $CLIENT_SECRET"
echo
echo -e "${YELLOW}Test Users:${NC}"
echo "Admin: username=admin, password=password"
echo "Regular User: username=user, password=password"
echo "API User: username=apiuser, password=password"
echo
echo -e "${YELLOW}To get a token for testing, use:${NC}"
echo "curl -X POST \\"
echo "  $KEYCLOAK_URL/realms/$REALM_NAME/protocol/openid-connect/token \\"
echo "  -d \"client_id=$CLIENT_ID\" \\"
echo "  -d \"client_secret=$CLIENT_SECRET\" \\"
echo "  -d \"grant_type=password\" \\"
echo "  -d \"username=user\" \\"
echo "  -d \"password=password\""
echo
echo -e "${YELLOW}To verify a token, use:${NC}"
echo "curl -X POST \\"
echo "  $KEYCLOAK_URL/realms/$REALM_NAME/protocol/openid-connect/token/introspect \\"
echo "  -d \"client_id=$CLIENT_ID\" \\"
echo "  -d \"client_secret=$CLIENT_SECRET\" \\"
echo "  -d \"token=YOUR_TOKEN_HERE\""
