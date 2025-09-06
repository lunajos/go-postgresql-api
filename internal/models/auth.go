package models

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Common errors
var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrAPIKeyNotFound     = errors.New("API key not found")
	ErrAPIKeyExpired      = errors.New("API key expired")
	ErrAPIKeyInactive     = errors.New("API key inactive")
	ErrDuplicateUsername  = errors.New("username already exists")
	ErrDuplicateEmail     = errors.New("email already exists")
	ErrDuplicateAPIKey    = errors.New("API key name already exists for this user")
)

// User represents a user in the system
type User struct {
	ID           int       `db:"id" json:"id"`
	Username     string    `db:"username" json:"username"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	KeycloakID   string    `db:"keycloak_id" json:"keycloak_id,omitempty"`
	AuthType     string    `db:"auth_type" json:"auth_type"`
	IsActive     bool      `db:"is_active" json:"is_active"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
	Roles        []Role    `json:"roles,omitempty"`
}

// Role represents a role in the system
type Role struct {
	ID          int       `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Description string    `db:"description" json:"description"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	Permissions []Permission `json:"permissions,omitempty"`
}

// Permission represents a permission in the system
type Permission struct {
	ID          int       `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Description string    `db:"description" json:"description"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

// APIKey represents an API key in the system
type APIKey struct {
	ID         int          `db:"id" json:"id"`
	UserID     int          `db:"user_id" json:"user_id"`
	KeyName    string       `db:"key_name" json:"key_name"`
	KeyPrefix  string       `db:"key_prefix" json:"key_prefix"`
	KeyHash    string       `db:"key_hash" json:"-"`
	IsActive   bool         `db:"is_active" json:"is_active"`
	ExpiresAt  sql.NullTime `db:"expires_at" json:"expires_at,omitempty"`
	LastUsedAt sql.NullTime `db:"last_used_at" json:"last_used_at,omitempty"`
	CreatedAt  time.Time    `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time    `db:"updated_at" json:"updated_at"`
	User       *User        `json:"user,omitempty"`
}

// APIKeyWithValue represents an API key with its clear text value
// This is only used when creating a new API key
type APIKeyWithValue struct {
	APIKey
	Value string `json:"value"`
}

// UserRepository handles database operations for users
type UserRepository struct {
	DB *sql.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

// FindByID finds a user by ID
func (r *UserRepository) FindByID(id int) (*User, error) {
	query := `
		SELECT id, username, email, password_hash, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	
	var user User
	err := r.DB.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	
	// Load user roles
	err = r.loadUserRoles(&user)
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

// FindByUsername finds a user by username
func (r *UserRepository) FindByUsername(username string) (*User, error) {
	query := `
		SELECT id, username, email, password_hash, keycloak_id, auth_type, is_active, created_at, updated_at
		FROM users
		WHERE username = $1
	`
	
	var user User
	err := r.DB.QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.KeycloakID,
		&user.AuthType,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	
	// Load user roles
	err = r.loadUserRoles(&user)
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

// FindByKeycloakID finds a user by Keycloak ID
func (r *UserRepository) FindByKeycloakID(keycloakID string) (*User, error) {
	query := `
		SELECT id, username, email, password_hash, keycloak_id, auth_type, is_active, created_at, updated_at
		FROM users
		WHERE keycloak_id = $1
	`
	
	var user User
	err := r.DB.QueryRow(query, keycloakID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.KeycloakID,
		&user.AuthType,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	
	// Load user roles
	err = r.loadUserRoles(&user)
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

// Update updates an existing user
func (r *UserRepository) Update(user *User) error {
	query := `
		UPDATE users
		SET username = $1, email = $2, is_active = $3, updated_at = NOW()
		WHERE id = $4
	`
	
	_, err := r.DB.Exec(
		query,
		user.Username,
		user.Email,
		user.IsActive,
		user.ID,
	)
	
	return err
}

// Create creates a new user
func (r *UserRepository) Create(user *User, password string) error {
	// Hash password if provided
	var passwordHash string
	var err error
	if password != "" {
		passwordHash, err = hashPassword(password)
		if err != nil {
			return err
		}
	}
	
	// Start transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	
	// Insert user
	query := `
		INSERT INTO users (username, email, password_hash, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	
	err = tx.QueryRow(
		query,
		user.Username,
		user.Email,
		passwordHash,
		user.IsActive,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	
	if err != nil {
		if strings.Contains(err.Error(), "unique constraint") {
			if strings.Contains(err.Error(), "username") {
				return ErrDuplicateUsername
			}
			if strings.Contains(err.Error(), "email") {
				return ErrDuplicateEmail
			}
		}
		return err
	}
	
	// Assign default role if roles are provided
	if len(user.Roles) > 0 {
		for _, role := range user.Roles {
			_, err = tx.Exec(
				"INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)",
				user.ID, role.ID,
			)
			if err != nil {
				return err
			}
		}
	} else {
		// Assign 'user' role by default
		_, err = tx.Exec(`
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE name = 'user'
		`, user.ID)
		if err != nil {
			return err
		}
	}
	
	// Commit transaction
	return tx.Commit()
}

// loadUserRoles loads roles for a user
func (r *UserRepository) loadUserRoles(user *User) error {
	query := `
		SELECT r.id, r.name, r.description, r.created_at
		FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`
	
	rows, err := r.DB.Query(query, user.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	
	user.Roles = []Role{}
	for rows.Next() {
		var role Role
		err := rows.Scan(
			&role.ID,
			&role.Name,
			&role.Description,
			&role.CreatedAt,
		)
		if err != nil {
			return err
		}
		
		// Load permissions for this role
		err = r.loadRolePermissions(&role)
		if err != nil {
			return err
		}
		
		user.Roles = append(user.Roles, role)
	}
	
	return rows.Err()
}

// loadRolePermissions loads permissions for a role
func (r *UserRepository) loadRolePermissions(role *Role) error {
	query := `
		SELECT p.id, p.name, p.description, p.created_at
		FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		WHERE rp.role_id = $1
	`
	
	rows, err := r.DB.Query(query, role.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	
	role.Permissions = []Permission{}
	for rows.Next() {
		var permission Permission
		err := rows.Scan(
			&permission.ID,
			&permission.Name,
			&permission.Description,
			&permission.CreatedAt,
		)
		if err != nil {
			return err
		}
		
		role.Permissions = append(role.Permissions, permission)
	}
	
	return rows.Err()
}

// APIKeyRepository handles database operations for API keys
type APIKeyRepository struct {
	DB *sql.DB
}

// NewAPIKeyRepository creates a new API key repository
func NewAPIKeyRepository(db *sql.DB) *APIKeyRepository {
	return &APIKeyRepository{DB: db}
}

// Create creates a new API key
func (r *APIKeyRepository) Create(userID int, keyName string, expiresAt *time.Time) (*APIKeyWithValue, error) {
	// Generate API key
	apiKeyValue, prefix, hash, err := generateAPIKey()
	if err != nil {
		return nil, err
	}
	
	// Start transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	
	// Insert API key
	query := `
		INSERT INTO api_keys (user_id, key_name, key_prefix, key_hash, is_active, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, TRUE, $5, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	
	var apiKey APIKey
	var nullExpiresAt sql.NullTime
	if expiresAt != nil {
		nullExpiresAt.Time = *expiresAt
		nullExpiresAt.Valid = true
	}
	
	err = tx.QueryRow(
		query,
		userID,
		keyName,
		prefix,
		hash,
		nullExpiresAt,
	).Scan(&apiKey.ID, &apiKey.CreatedAt, &apiKey.UpdatedAt)
	
	if err != nil {
		if strings.Contains(err.Error(), "unique constraint") {
			return nil, ErrDuplicateAPIKey
		}
		return nil, err
	}
	
	// Commit transaction
	err = tx.Commit()
	if err != nil {
		return nil, err
	}
	
	// Return API key with value
	apiKey.UserID = userID
	apiKey.KeyName = keyName
	apiKey.KeyPrefix = prefix
	apiKey.KeyHash = hash
	apiKey.IsActive = true
	apiKey.ExpiresAt = nullExpiresAt
	
	return &APIKeyWithValue{
		APIKey: apiKey,
		Value:  apiKeyValue,
	}, nil
}

// FindByPrefix finds an API key by its prefix
func (r *APIKeyRepository) FindByPrefix(prefix string) (*APIKey, error) {
	query := `
		SELECT id, user_id, key_name, key_prefix, key_hash, is_active, expires_at, last_used_at, created_at, updated_at
		FROM api_keys
		WHERE key_prefix = $1
	`
	
	var apiKey APIKey
	err := r.DB.QueryRow(query, prefix).Scan(
		&apiKey.ID,
		&apiKey.UserID,
		&apiKey.KeyName,
		&apiKey.KeyPrefix,
		&apiKey.KeyHash,
		&apiKey.IsActive,
		&apiKey.ExpiresAt,
		&apiKey.LastUsedAt,
		&apiKey.CreatedAt,
		&apiKey.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAPIKeyNotFound
		}
		return nil, err
	}
	
	return &apiKey, nil
}

// UpdateLastUsed updates the last_used_at field of an API key
func (r *APIKeyRepository) UpdateLastUsed(id int) error {
	_, err := r.DB.Exec(
		"UPDATE api_keys SET last_used_at = NOW(), updated_at = NOW() WHERE id = $1",
		id,
	)
	return err
}

// ValidateAPIKey validates an API key
func (r *APIKeyRepository) ValidateAPIKey(apiKeyValue string) (*APIKey, error) {
	// Extract prefix from API key
	parts := strings.Split(apiKeyValue, ".")
	if len(parts) != 2 {
		return nil, ErrInvalidCredentials
	}
	prefix := parts[0]
	
	// Find API key by prefix
	apiKey, err := r.FindByPrefix(prefix)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	
	// Check if API key is active
	if !apiKey.IsActive {
		return nil, ErrAPIKeyInactive
	}
	
	// Check if API key is expired
	if apiKey.ExpiresAt.Valid && apiKey.ExpiresAt.Time.Before(time.Now()) {
		return nil, ErrAPIKeyExpired
	}
	
	// Verify API key hash
	if !verifyAPIKey(apiKeyValue, apiKey.KeyHash) {
		return nil, ErrInvalidCredentials
	}
	
	// Update last used timestamp
	err = r.UpdateLastUsed(apiKey.ID)
	if err != nil {
		return nil, err
	}
	
	return apiKey, nil
}

// GetUserAPIKeys gets all API keys for a user
func (r *APIKeyRepository) GetUserAPIKeys(userID int) ([]APIKey, error) {
	query := `
		SELECT id, user_id, key_name, key_prefix, is_active, expires_at, last_used_at, created_at, updated_at
		FROM api_keys
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	
	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	apiKeys := []APIKey{}
	for rows.Next() {
		var apiKey APIKey
		err := rows.Scan(
			&apiKey.ID,
			&apiKey.UserID,
			&apiKey.KeyName,
			&apiKey.KeyPrefix,
			&apiKey.IsActive,
			&apiKey.ExpiresAt,
			&apiKey.LastUsedAt,
			&apiKey.CreatedAt,
			&apiKey.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		
		apiKeys = append(apiKeys, apiKey)
	}
	
	return apiKeys, rows.Err()
}

// Deactivate deactivates an API key
func (r *APIKeyRepository) Deactivate(id int, userID int) error {
	result, err := r.DB.Exec(
		"UPDATE api_keys SET is_active = FALSE, updated_at = NOW() WHERE id = $1 AND user_id = $2",
		id, userID,
	)
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rowsAffected == 0 {
		return ErrAPIKeyNotFound
	}
	
	return nil
}

// generateAPIKey generates a new API key with prefix, value, and hash
func generateAPIKey() (string, string, string, error) {
	// Generate random bytes for the API key
	keyBytes := make([]byte, 32)
	_, err := rand.Read(keyBytes)
	if err != nil {
		return "", "", "", err
	}
	
	// Encode as base64
	keyValue := base64.RawURLEncoding.EncodeToString(keyBytes)
	
	// Create prefix (first 8 characters)
	prefix := keyValue[:8]
	
	// Create full API key (prefix.value)
	apiKey := fmt.Sprintf("%s.%s", prefix, keyValue)
	
	// Hash the API key for storage
	hash := hashAPIKey(apiKey)
	
	return apiKey, prefix, hash, nil
}

// hashAPIKey creates a SHA-256 hash of an API key
func hashAPIKey(apiKey string) string {
	hash := sha256.Sum256([]byte(apiKey))
	return hex.EncodeToString(hash[:])
}

// verifyAPIKey verifies an API key against a hash
func verifyAPIKey(apiKey, hash string) bool {
	computedHash := hashAPIKey(apiKey)
	return computedHash == hash
}

// hashPassword creates a bcrypt hash of a password
func hashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// checkPassword compares a password with a hash
func checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// HasPermission checks if a user has a specific permission
func (u *User) HasPermission(permissionName string) bool {
	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			if permission.Name == permissionName {
				return true
			}
		}
	}
	return false
}

// HasRole checks if a user has a specific role
func (u *User) HasRole(roleName string) bool {
	for _, role := range u.Roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}
