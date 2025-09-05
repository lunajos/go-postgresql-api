# API Endpoints Documentation

This document provides detailed information about the available API endpoints, including request/response formats, status codes, and examples.

## Base URL

When running locally, the API is available at:

```
http://localhost:1997
```

## Modular API Paths

The API uses modular base paths that can be configured via environment variables:

```
ROUTE_HEALTH_PATH=/health
ROUTE_API_V1_PATH=/api/v1
ROUTE_MESSAGE_API_V1_PATH=/message-api/v1
ROUTE_WEBHOOK_PATH=/webhook
ROUTE_SWAGGER_PATH=/swagger
```

This allows you to easily change the base paths for different API groups without modifying code.

## Authentication

Currently, the API does not implement authentication. This is marked as a TODO item in the codebase and will be implemented in future versions.

## Endpoints

### Health Check

Used to verify the API is running and get the current version.

**Endpoint:** `GET /health`

**Response:**
- Status Code: 200 OK
- Content-Type: application/json

**Response Body:**
```json
{
  "status": "ok",
  "version": "dev"
}
```

**Example Request:**
```bash
curl -X GET http://localhost:1997/health
```

### SMS API Endpoints

#### Send SMS

**Endpoint:** `POST /api/v1/sms/send`

**Description:** Send a single SMS message.

**TODO:** Implement the handler to:
1. Parse the request body for SMS details (recipient, message, etc.)
2. Validate the input
3. Send the SMS through your SMS provider
4. Return a response with the SMS ID and status

#### Send Bulk SMS

**Endpoint:** `POST /api/v1/sms/send-bulk`

**Description:** Send multiple SMS messages in a single request.

**TODO:** Implement the handler to:
1. Parse the request body for bulk SMS details (recipients, message, etc.)
2. Validate the input
3. Send the SMS messages through your SMS provider
4. Return a response with the bulk SMS ID and status

#### Get SMS Status

**Endpoint:** `GET /api/v1/sms/status/:id`

**Description:** Get the status of a previously sent SMS message.

**TODO:** Implement the handler to:
1. Get the SMS ID from the URL parameter
2. Retrieve the SMS status from your database or SMS provider
3. Return the status in the response

#### Get SMS History

**Endpoint:** `GET /api/v1/sms/history`

**Description:** Get the history of sent SMS messages.

**TODO:** Implement the handler to:
1. Parse query parameters for filtering (date range, status, etc.)
2. Retrieve SMS history from your database
3. Return the history in the response

### Webhook Endpoints

#### Delivery Status Webhook

**Endpoint:** `POST /api/v1/webhook/delivery-status`

**Description:** Webhook for receiving delivery status updates from SMS providers.

**TODO:** Implement the handler to:
1. Parse the webhook payload
2. Update the SMS status in your database
3. Return a success response

#### Inbound Webhook

**Endpoint:** `POST /api/v1/webhook/inbound`

**Description:** Webhook for receiving inbound SMS messages.

**TODO:** Implement the handler to:
1. Parse the webhook payload for inbound SMS
2. Process the inbound SMS (store in database, trigger notifications, etc.)
3. Return a success response

#### Sinch Delivery Status Webhook

**Endpoint:** `POST /api/v1/webhook/sinch/delivery-status`

**Description:** Webhook for receiving delivery status updates from Sinch.

**TODO:** Implement the handler to:
1. Parse the Sinch-specific webhook payload
2. Update the SMS status in your database
3. Return a success response

#### Sinch Inbound Webhook

**Endpoint:** `POST /api/v1/webhook/sinch/inbound`

**Description:** Webhook for receiving inbound SMS messages from Sinch.

**TODO:** Implement the handler to:
1. Parse the Sinch-specific webhook payload for inbound SMS
2. Process the inbound SMS (store in database, trigger notifications, etc.)
3. Return a success response

### Message API Endpoints

#### Send SMS

**Endpoint:** `POST /message-api/v1/send-sms`

**Description:** Send a single SMS message through the Message API.

**TODO:** Implement the handler to:
1. Parse the request body for SMS details
2. Validate the input
3. Send the SMS through your SMS provider
4. Return a response with the SMS ID and status

#### Send MMS

**Endpoint:** `POST /message-api/v1/send-mms`

**Description:** Send a multimedia message.

**TODO:** Implement the handler to:
1. Parse the request body for MMS details (recipient, message, media, etc.)
2. Validate the input
3. Send the MMS through your MMS provider
4. Return a response with the MMS ID and status

#### Message Stats

**Endpoint:** `POST /message-api/v1/message-stats`

**Description:** Get statistics about sent messages.

**TODO:** Implement the handler to:
1. Parse the request body for stats criteria
2. Query your database for message statistics
3. Return the stats in the response

#### Number Lookup

**Endpoint:** `POST /message-api/v1/number-lookup`

**Description:** Look up information about a phone number.

**TODO:** Implement the handler to:
1. Parse the request body for the phone number
2. Perform a lookup using a phone number validation service
3. Return the lookup results

#### Batch Number Lookup

**Endpoint:** `POST /message-api/v1/batch-number-lookup`

**Description:** Look up information about multiple phone numbers.

**TODO:** Implement the handler to:
1. Parse the request body for multiple phone numbers
2. Perform lookups using a phone number validation service
3. Return the batch lookup results

### Configuration Endpoints

#### Get Webhook Configuration

**Endpoint:** `GET /message-api/v1/config/:number/:channel/webhooks`

**Description:** Get webhook configuration for a specific number and channel.

**TODO:** Implement the handler to:
1. Get the number and channel from URL parameters
2. Retrieve webhook configuration from your database
3. Return the configuration in the response

#### Update Webhook Configuration

**Endpoint:** `POST /message-api/v1/config/:number/:channel/webhooks`

**Description:** Update webhook configuration for a specific number and channel.

**TODO:** Implement the handler to:
1. Get the number and channel from URL parameters
2. Parse the request body for webhook configuration
3. Update the configuration in your database
4. Return a success response

#### Get Sending Configuration

**Endpoint:** `GET /message-api/v1/config/:number/:channel/sending`

**Description:** Get sending configuration for a specific number and channel.

**TODO:** Implement the handler to:
1. Get the number and channel from URL parameters
2. Retrieve sending configuration from your database
3. Return the configuration in the response

#### Update Sending Configuration

**Endpoint:** `POST /message-api/v1/config/:number/:channel/sending`

**Description:** Update sending configuration for a specific number and channel.

**TODO:** Implement the handler to:
1. Get the number and channel from URL parameters
2. Parse the request body for sending configuration
3. Update the configuration in your database
4. Return a success response

#### Get Opt-out Configuration

**Endpoint:** `GET /message-api/v1/config/:number/:channel/opt-out`

**Description:** Get opt-out configuration for a specific number and channel.

**TODO:** Implement the handler to:
1. Get the number and channel from URL parameters
2. Retrieve opt-out configuration from your database
3. Return the configuration in the response

#### Update Opt-out Configuration

**Endpoint:** `POST /message-api/v1/config/:number/:channel/opt-out`

**Description:** Update opt-out configuration for a specific number and channel.

**TODO:** Implement the handler to:
1. Get the number and channel from URL parameters
2. Parse the request body for opt-out configuration
3. Update the configuration in your database
4. Return a success response

### Test Endpoints

#### Test Send SMS

**Endpoint:** `POST /message-api/v1/test/send-sms`

**Description:** Send a test SMS message.

**TODO:** Implement the handler to:
1. Parse the request body for test SMS details
2. Send a test SMS (possibly to a test number or in sandbox mode)
3. Return a response with the test SMS ID and status

#### Test Send Bulk SMS

**Endpoint:** `POST /message-api/v1/test/send-bulk-sms`

**Description:** Send multiple test SMS messages.

**TODO:** Implement the handler to:
1. Parse the request body for test bulk SMS details
2. Send test SMS messages (possibly to test numbers or in sandbox mode)
3. Return a response with the test bulk SMS ID and status

#### Test Trigger Webhook

**Endpoint:** `POST /message-api/v1/test/trigger-webhook`

**Description:** Trigger a test webhook.

**TODO:** Implement the handler to:
1. Parse the request body for webhook details
2. Trigger a test webhook to the specified URL
3. Return a response with the webhook result

#### Test Get Status

**Endpoint:** `GET /message-api/v1/test/status/:id`

**Description:** Get the status of a test message.

**TODO:** Implement the handler to:
1. Get the test message ID from the URL parameter
2. Retrieve the test message status
3. Return the status in the response

### Webhook Receive Endpoint

**Endpoint:** `POST /webhook/receive`

**Description:** General webhook endpoint for receiving callbacks.

**TODO:** Implement the handler to:
1. Parse the webhook payload
2. Process the webhook (store in database, trigger notifications, etc.)
3. Return a success response

### Swagger Documentation

**Endpoint:** `GET /swagger/*`

**Description:** Swagger UI for API documentation.

**TODO:** Implement Swagger documentation for all API endpoints.

## Status Codes

The API uses standard HTTP status codes:

- `200 OK`: The request was successful
- `201 Created`: A new resource was successfully created
- `400 Bad Request`: The request was invalid or cannot be served
- `404 Not Found`: The requested resource does not exist
- `500 Internal Server Error`: An error occurred on the server

## Error Handling

Errors are returned as plain text with appropriate HTTP status codes. Future versions will implement a standardized error response format.

## Rate Limiting

Currently, the API does not implement rate limiting. This is marked as a TODO item in the codebase and will be implemented in future versions.

## Future Endpoints

The following endpoints are planned for future implementation:

- `GET /items`: List all items
- `GET /items/{id}`: Get a specific item by ID
- `PUT /items/{id}`: Update an existing item
- `DELETE /items/{id}`: Delete an item
