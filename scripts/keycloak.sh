#! /bin/bash

set -e

source .env


# Keycloak configuration
KEYCLOAK_ENABLED=true
KEYCLOAK_SERVER_URL=http://192.168.1.195:8180
KEYCLOAK_REALM=raging-racoons
KEYCLOAK_CLIENT_ID=api-client
KEYCLOAK_CLIENT_SECRET=your-client-secret
ADMIN_USER="admin"
ADMIN_PASS="password"

TOKEN=$(curl -s -X POST "$KEYCLOAK_SERVER_URL/realms/master/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "client_id=admin-cli" \
  -d "grant_type=password" \
  -d "username=$ADMIN_USER" \
  -d "password=$ADMIN_PASS" | jq -r '.access_token')


curl -s -X POST "$KEYCLOAK_SERVER_URL/admin/realms" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"realm":"'"$KEYCLOAK_REALM"'","enabled":true,"sslRequired":"external"}'


# 1) Create the client
curl -s -X POST "$KEYCLOAK_SERVER_URL/admin/realms/$KEYCLOAK_REALM/clients" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "clientId": "'"$KEYCLOAK_CLIENT_ID"'",
    "protocol": "openid-connect",
    "publicClient": false,
    "clientAuthenticatorType": "client-secret",
    "standardFlowEnabled": false,
    "directAccessGrantsEnabled": false,
    "serviceAccountsEnabled": true
  }' -o /dev/null -D /tmp/kc_client_headers

# 2) Get the new client's UUID (either from Location header or by lookup)
CLIENT_UUID=$(awk -F/ '/^Location:/ {print $NF}' /tmp/kc_client_headers | tr -d '\r\n')
if [ -z "$CLIENT_UUID" ]; then
  CLIENT_UUID=$(curl -s -H "Authorization: Bearer $TOKEN" \
    "$KEYCLOAK_SERVER_URL/admin/realms/$KEYCLOAK_REALM/clients?clientId=$KEYCLOAK_CLIENT_ID" | jq -r '.[0].id')
fi

# 3) Retrieve (or generate) the client secret
SECRET=$(curl -s -H "Authorization: Bearer $TOKEN" \
  "$KEYCLOAK_SERVER_URL/admin/realms/$KEYCLOAK_REALM/clients/$CLIENT_UUID/client-secret" | jq -r '.value')

echo "CLIENT_UUID=$CLIENT_UUID"
echo "CLIENT_SECRET=$SECRET"


