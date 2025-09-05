package api

import (
	"encoding/json"
	"net/http"

	"github.com/raging-racoons/api/internal/models"
)

// ItemHandler handles item-related requests
type ItemHandler struct {
	repo *models.ItemRepository
}

// NewItemHandler creates a new item handler
func NewItemHandler(repo *models.ItemRepository) *ItemHandler {
	return &ItemHandler{
		repo: repo,
	}
}

// CreateItemRequest represents the request to create a new item
type CreateItemRequest struct {
	Name string `json:"name"`
}

// Create handles the creation of a new item
func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	// TODO: Add authentication middleware
	// TODO: Add request validation
	// TODO: Add business rules for item creation
	// TODO: Add rate limiting

	var req CreateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Basic validation
	if req.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	// Create item
	item, err := h.repo.Create(req.Name)
	if err != nil {
		http.Error(w, "Failed to create item", http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}
