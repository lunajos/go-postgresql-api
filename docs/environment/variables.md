# Environment Variables Guide

This document provides details on all environment variables used by the Raging Racoons API.

## Environment Variables Reference

The application uses environment variables for configuration. These can be set directly in your environment or through a `.env` file in the project root.

### Server Configuration

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `SERVER_HOST` | Host address to bind the server | `0.0.0.0` | `localhost` |
| `SERVER_PORT` | Port to bind the server | `8080` | `3000` |
| `SERVER_READ_TIMEOUT` | HTTP read timeout | `5s` | `10s` |
| `SERVER_WRITE_TIMEOUT` | HTTP write timeout | `10s` | `15s` |
| `SERVER_IDLE_TIMEOUT` | HTTP idle timeout | `120s` | `180s` |

### Database Configuration

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `DB_HOST` | PostgreSQL host | `localhost` | `postgres` |
| `DB_PORT` | PostgreSQL port | `5432` | `5433` |
| `DB_USER` | PostgreSQL username | `postgres` | `api_user` |
| `DB_PASSWORD` | PostgreSQL password | `postgres` | `secure_password` |
| `DB_NAME` | PostgreSQL database name | `postgres` | `api_db` |
| `DB_SSLMODE` | PostgreSQL SSL mode | `disable` | `require` |

## Setting Up Environment Variables

### Local Development

1. Copy the example environment file:

```bash
cp .env.example .env
```

2. Edit the `.env` file with your specific configuration:

```bash
# Server configuration
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
SERVER_READ_TIMEOUT=5s
SERVER_WRITE_TIMEOUT=10s
SERVER_IDLE_TIMEOUT=120s

# Database configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=api_user
DB_PASSWORD=secure_password
DB_NAME=api_db
DB_SSLMODE=disable
```

### Docker Development

When using Docker Compose, environment variables can be set in the `docker-compose.yml` file:

```yaml
services:
  api:
    environment:
      - SERVER_HOST=0.0.0.0
      - SERVER_PORT=8080
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_USER=postgres
      - DB_PASSWORD=postgres
      - DB_NAME=postgres
      - DB_SSLMODE=disable
```

### Production Deployment

For production environments, it's recommended to set environment variables through your deployment platform rather than using a `.env` file.

#### Example for systemd service

```
[Unit]
Description=Raging Racoons API
After=network.target

[Service]
User=api
WorkingDirectory=/opt/api
ExecStart=/opt/api/api
Restart=always
RestartSec=5
StandardOutput=syslog
StandardError=syslog
SyslogIdentifier=api
Environment=SERVER_HOST=0.0.0.0
Environment=SERVER_PORT=8080
Environment=DB_HOST=localhost
Environment=DB_PORT=5432
Environment=DB_USER=api_user
Environment=DB_PASSWORD=secure_password
Environment=DB_NAME=api_db
Environment=DB_SSLMODE=disable

[Install]
WantedBy=multi-user.target
```

## Security Considerations

- Never commit `.env` files containing real credentials to version control
- Use environment-specific variables for different deployment environments
- Consider using a secrets management solution for production environments
- Rotate database passwords regularly
