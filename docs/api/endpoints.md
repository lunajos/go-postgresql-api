# API Endpoints Documentation

This document provides detailed information about the available API endpoints, including request/response formats, status codes, and examples.

## Base URL

When running locally, the API is available at:

```
http://localhost:8080
```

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
curl -X GET http://localhost:8080/health
```

**Example Response:**
```json
{
  "status": "ok",
  "version": "dev"
}
```

### Create Item

Creates a new item in the database.

**Endpoint:** `POST /items`

**Request:**
- Content-Type: application/json

**Request Body:**
```json
{
  "name": "string"
}
```

**Response:**
- Status Code: 201 Created
- Content-Type: application/json

**Response Body:**
```json
{
  "id": 1,
  "name": "string",
  "created_at": "2025-09-05T16:04:44Z"
}
```

**Error Responses:**

1. Invalid Request
   - Status Code: 400 Bad Request
   - Response: `Invalid request payload`

2. Missing Name
   - Status Code: 400 Bad Request
   - Response: `Name is required`

3. Server Error
   - Status Code: 500 Internal Server Error
   - Response: `Failed to create item`

**Example Request:**
```bash
curl -X POST http://localhost:8080/items \
  -H "Content-Type: application/json" \
  -d '{"name": "Example Item"}'
```

**Example Response:**
```json
{
  "id": 1,
  "name": "Example Item",
  "created_at": "2025-09-05T16:04:44Z"
}
```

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
