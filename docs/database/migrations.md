# Database Migrations Guide

This document explains how to work with database migrations in the Raging Racoons API.

## What are Migrations?

Database migrations are a way to manage changes to your database schema over time. They allow you to:

1. Track changes to your database schema in version control
2. Apply schema changes consistently across different environments
3. Roll back changes if needed
4. Collaborate with team members on database changes

## Migration Options

The API provides two ways to handle database migrations:

### Option 1: Automatic Migrations (Default)

By default, the API will automatically run migrations on startup. This ensures that your database schema is always up-to-date with the latest changes.

To use automatic migrations:

```
# In your .env file
RUN_MIGRATIONS=true  # This is the default, so you can also omit this line
```

### Option 2: Disable Migrations

If you prefer to manage your database schema manually or if you don't have sufficient database permissions to run migrations, you can disable automatic migrations:

```
# In your .env file
RUN_MIGRATIONS=false
```

When migrations are disabled, the API will skip the migration step on startup and assume that the database schema is already set up correctly.

## Permission Requirements for Migrations

For migrations to work properly, your database user needs the following permissions:

1. CREATE TABLE - To create new tables
2. ALTER TABLE - To modify existing tables
3. CREATE INDEX - To create indexes
4. REFERENCES - To create foreign keys
5. OWNERSHIP of the public schema - To create and manage the schema_migrations table

## Manual Migration Management

If you've disabled automatic migrations, you'll need to manage your database schema manually. You can:

### 1. Apply Migrations Manually

Install the golang-migrate CLI tool:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Then run migrations manually:

```bash
migrate -path ./migrations -database "postgresql://user:password@localhost:5432/dbname?sslmode=disable" up
```

### 2. Create the Schema Manually

You can also create the database schema manually using the SQL scripts in the `migrations` directory:

```bash
psql -U your_user -d your_database -f migrations/000001_create_items_table.up.sql
```

## Creating New Migrations

To create a new migration:

1. Create two new files in the `migrations` directory:
   - `NNNNNN_description.up.sql` - The migration to apply
   - `NNNNNN_description.down.sql` - The migration to roll back

2. Follow the naming convention:
   - Use a 6-digit sequential number (e.g., 000002)
   - Add a descriptive name (e.g., add_user_table)
   - Example: `000002_add_user_table.up.sql`

3. Write your SQL statements:
   - In the `.up.sql` file, write the SQL to apply the change
   - In the `.down.sql` file, write the SQL to revert the change

Example:

```sql
-- 000002_add_user_table.up.sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL
);

-- 000002_add_user_table.down.sql
DROP TABLE IF EXISTS users;
```

## Troubleshooting

### Permission Denied Errors

If you see errors like:

```
Failed to run migrations: failed to create migration driver: pq: permission denied for schema public
```

You have two options:

1. Grant the necessary permissions to your database user (see the Permission Requirements section)
2. Disable automatic migrations by setting `RUN_MIGRATIONS=false` in your `.env` file

### Dirty Database State

If a migration fails halfway through, the database may be left in a "dirty" state. To fix this:

```bash
# Force the database to a specific version
migrate -path ./migrations -database "postgresql://user:password@localhost:5432/dbname?sslmode=disable" force VERSION
```

Replace VERSION with the version number you want to force.
