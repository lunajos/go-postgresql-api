# Docker PostgreSQL Setup

This document explains how the PostgreSQL database is configured in the Docker environment and how to manage it.

## Temporary Storage Configuration

The PostgreSQL database in our Docker setup is configured to use a temporary storage location (`/tmp/postgres_data`). This provides several benefits:

1. **Clean separation** between your development Docker database and any system-installed PostgreSQL instances
2. **Easy reset** - you can start from scratch whenever needed
3. **Isolation** - changes to this database won't affect other applications

## Database Reset

To reset the database to a clean state, use the provided reset script:

```bash
./scripts/reset-db.sh
```

This script will:
1. Stop all Docker containers
2. Remove the temporary PostgreSQL data directory
3. Create a fresh data directory with proper permissions
4. Restart the Docker containers with a clean database

## Manual Reset

If you prefer to reset the database manually:

```bash
# Stop containers
docker-compose down

# Remove PostgreSQL data
sudo rm -rf /tmp/postgres_data
mkdir -p /tmp/postgres_data
chmod 700 /tmp/postgres_data

# Start containers
docker-compose up -d
```

## Changing Storage Location

If you want to use a different location for PostgreSQL data, edit the `docker-compose.yml` file:

```yaml
volumes:
  - ./scripts/init-db.sql:/docker-entrypoint-initdb.d/init-db.sql
  - /your/custom/path:/var/lib/postgresql/data
```

## Persistent Storage

If you need persistent storage instead of temporary storage, you can revert to using Docker named volumes:

```yaml
volumes:
  - ./scripts/init-db.sql:/docker-entrypoint-initdb.d/init-db.sql
  - postgres_data:/var/lib/postgresql/data

volumes:
  postgres_data:
```

This will store the PostgreSQL data in a Docker-managed volume that persists across container restarts.
