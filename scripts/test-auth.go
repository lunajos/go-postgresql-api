package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)

const baseURL = "http://localhost:9999"

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateAPIKeyRequest struct {
	Name      string     `json:"name"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type APIKeyResponse struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	KeyName   string    `json:"key_name"`
	KeyPrefix string    `json:"key_prefix"`
	Value     string    `json:"value"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func main() {
	// Register a new user
	fmt.Println("Registering a new user...")
	user, err := registerUser("testuser", "test@example.com", "password123")
	if err != nil {
		fmt.Printf("Error registering user: %v\n", err)
		return
	}
	fmt.Printf("User registered: %+v\n", user)

	// Create an API key for the user
	fmt.Println("\nCreating an API key...")
	apiKey, err := createAPIKey("My Test API Key")
	if err != nil {
		fmt.Printf("Error creating API key: %v\n", err)
		return
	}
	fmt.Printf("API key created: %+v\n", apiKey)

	// Test the API key
	fmt.Println("\nTesting API key authentication...")
	success, err := testAPIKey(apiKey.Value)
	if err != nil {
		fmt.Printf("Error testing API key: %v\n", err)
		return
	}
	if success {
		fmt.Println("API key authentication successful!")
	} else {
		fmt.Println("API key authentication failed.")
	}
}

func registerUser(username, email, password string) (map[string]interface{}, error) {
	reqBody := RegisterRequest{
		Username: username,
		Email:    email,
		Password: password,
	}
	
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}
	
	resp, err := http.Post(baseURL+"/auth/register", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}
	
	var result map[string]interface{}
	err = json.Unmarshal(body, &result)
	if err != nil {
		return nil, err
	}
	
	return result, nil
}

func createAPIKey(name string) (*APIKeyResponse, error) {
	reqBody := CreateAPIKeyRequest{
		Name: name,
	}
	
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}
	
	req, err := http.NewRequest("POST", baseURL+"/auth/api-keys", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}
	
	var result APIKeyResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		return nil, err
	}
	
	return &result, nil
}

func testAPIKey(apiKey string) (bool, error) {
	req, err := http.NewRequest("GET", baseURL+"/health", nil)
	if err != nil {
		return false, err
	}
	
	req.Header.Set("X-API-Key", apiKey)
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	
	return resp.StatusCode == http.StatusOK, nil
}
