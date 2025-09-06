#!/bin/bash
set -e

# Configuration
API_URL="http://localhost:9999"
MESSAGE_API_PATH="/message-api/v1"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Testing SMS Endpoint${NC}"
echo "API URL: $API_URL$MESSAGE_API_PATH"
echo

# Test the SMS endpoint
echo -e "${YELLOW}Test: Send Test SMS${NC}"
TEST_SMS_RESPONSE=$(curl -s -w "%{http_code}" -o /tmp/test_sms_output.txt \
  -X POST \
  -H "Content-Type: application/json" \
  -d '{
    "to": "+1234567890",
    "from": "+0987654321",
    "message": "This is a test SMS message"
  }' \
  "$API_URL$MESSAGE_API_PATH/test/send-sms")

if [ "$TEST_SMS_RESPONSE" -eq 200 ]; then
  echo -e "${GREEN}Test SMS sent successfully.${NC}"
  echo "Response body:"
  cat /tmp/test_sms_output.txt | jq '.'
else
  echo -e "${RED}Failed to send test SMS. HTTP response code: $TEST_SMS_RESPONSE${NC}"
  echo "Response body:"
  cat /tmp/test_sms_output.txt
fi

# Clean up temporary files
rm -f /tmp/test_sms_output.txt

echo -e "\n${GREEN}SMS endpoint testing completed.${NC}"
