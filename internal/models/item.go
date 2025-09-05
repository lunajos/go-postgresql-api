package models

import (
	"database/sql"
	"fmt"
	"time"
)

// Item represents an item in the database
type Item struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// ItemRepository handles database operations for items
type ItemRepository struct {
	db *sql.DB
}

// NewItemRepository creates a new item repository
func NewItemRepository(db *sql.DB) *ItemRepository {
	return &ItemRepository{db: db}
}

// Create inserts a new item into the database
func (r *ItemRepository) Create(name string) (*Item, error) {
	// TODO: Add validation for item name

	query := `
		INSERT INTO items (name, created_at)
		VALUES ($1, $2)
		RETURNING id, name, created_at
	`

	now := time.Now().UTC()
	item := &Item{
		Name:      name,
		CreatedAt: now,
	}

	err := r.db.QueryRow(query, item.Name, item.CreatedAt).Scan(
		&item.ID,
		&item.Name,
		&item.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create item: %w", err)
	}

	return item, nil
}

// GetByID retrieves an item by its ID
func (r *ItemRepository) GetByID(id int64) (*Item, error) {
	query := `
		SELECT id, name, created_at
		FROM items
		WHERE id = $1
	`

	item := &Item{}
	err := r.db.QueryRow(query, id).Scan(
		&item.ID,
		&item.Name,
		&item.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("item not found: %d", id)
		}
		return nil, fmt.Errorf("failed to get item: %w", err)
	}

	return item, nil
}

// List retrieves all items
func (r *ItemRepository) List() ([]*Item, error) {
	query := `
		SELECT id, name, created_at
		FROM items
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to list items: %w", err)
	}
	defer rows.Close()

	var items []*Item
	for rows.Next() {
		item := &Item{}
		if err := rows.Scan(&item.ID, &item.Name, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan item: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating items: %w", err)
	}

	return items, nil
}
