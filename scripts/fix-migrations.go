package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Error loading .env file:", err)
	}

	// Check command line arguments
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run scripts/fix-migrations.go [command] [version]")
		fmt.Println("Commands: force, version")
		os.Exit(1)
	}

	command := os.Args[1]
	var version uint64
	
	// Version parameter is required for force command
	if command == "force" {
		if len(os.Args) < 3 {
			fmt.Println("Error: Version parameter is required for force command")
			fmt.Println("Usage: go run scripts/fix-migrations.go force [version]")
			os.Exit(1)
		}
		
		versionStr := os.Args[2]
		var err error
		version, err = strconv.ParseUint(versionStr, 10, 64)
		if err != nil {
			log.Fatalf("Invalid version number: %s", versionStr)
		}
	}

	// Database connection parameters
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "postgres")
	dbSSLMode := getEnv("DB_SSLMODE", "disable")

	// Create PostgreSQL connection string
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dbHost, dbPort, dbUser, dbPassword, dbName, dbSSLMode)

	// Connect to database
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Check connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Create migration driver
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatalf("Failed to create migration driver: %v", err)
	}

	// Create migration instance
	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"postgres", driver)
	if err != nil {
		log.Fatalf("Failed to create migration instance: %v", err)
	}

	// Execute command
	switch command {
	case "force":
		err = m.Force(int(version))
		if err != nil {
			log.Fatalf("Failed to force version: %v", err)
		}
		fmt.Printf("Successfully forced migration version to %d\n", version)
	case "version":
		version, dirty, err := m.Version()
		if err != nil {
			log.Fatalf("Failed to get version: %v", err)
		}
		fmt.Printf("Current migration version: %d, Dirty: %v\n", version, dirty)
	default:
		log.Fatalf("Unknown command: %s", command)
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
