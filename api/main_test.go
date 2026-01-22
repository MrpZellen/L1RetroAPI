//Claude made this cause im lazy

//you may scold me later josh arbon john distributed

package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"
)

const (
	baseURL      = "http://localhost:3030"
	testEmail    = "testuser@example.com"
	testPassword = "testpass123"
)

// Helper function to make POST requests with form data
func makeRequest(method, endpoint string, formData url.Values) (*http.Response, string, error) {
	var req *http.Request
	var err error

	if formData != nil {
		req, err = http.NewRequest(method, baseURL+endpoint, bytes.NewBufferString(formData.Encode()))
		if err != nil {
			return nil, "", err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req, err = http.NewRequest(method, baseURL+endpoint, nil)
		if err != nil {
			return nil, "", err
		}
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}

	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return resp, "", err
	}

	return resp, string(body), nil
}

func TestAPIEndpoints(t *testing.T) {
	fmt.Println("Starting API tests - make sure server is running on :3030")

	// Test 1: Create User
	t.Run("CreateUser", func(t *testing.T) {
		formData := url.Values{}
		formData.Set("email", testEmail)
		formData.Set("password", testPassword)
		formData.Set("name", "Test User")
		formData.Set("streetAddress", "123 Test Street")

		resp, body, err := makeRequest("POST", "/user", formData)
		if err != nil {
			t.Fatalf("Failed to create user: %v", err)
		}

		fmt.Printf("Create User Response (%d): %s\n", resp.StatusCode, body)

		if resp.StatusCode != 201 {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}
	})

	// Test 2: Create Game
	t.Run("CreateGame", func(t *testing.T) {
		formData := url.Values{}
		formData.Set("title", "The Legend of Zelda")
		formData.Set("year", "1986")
		formData.Set("genre", "Adventure")
		formData.Set("platform", "NES")
		formData.Set("rating", "9.5")
		formData.Set("condition", "Good")
		formData.Set("email", testEmail)
		formData.Set("password", testPassword)

		resp, body, err := makeRequest("POST", "/games", formData)
		if err != nil {
			t.Fatalf("Failed to create game: %v", err)
		}

		fmt.Printf("Create Game Response (%d): %s\n", resp.StatusCode, body)

		if resp.StatusCode != 201 {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}
	})

	// Test 3: Create Another Game
	t.Run("CreateSecondGame", func(t *testing.T) {
		formData := url.Values{}
		formData.Set("title", "Super Mario Bros")
		formData.Set("year", "1985")
		formData.Set("genre", "Platformer")
		formData.Set("platform", "NES")
		formData.Set("rating", "9.8")
		formData.Set("condition", "Excellent")
		formData.Set("email", testEmail)
		formData.Set("password", testPassword)

		resp, body, err := makeRequest("POST", "/games", formData)
		if err != nil {
			t.Fatalf("Failed to create game: %v", err)
		}

		fmt.Printf("Create Second Game Response (%d): %s\n", resp.StatusCode, body)

		if resp.StatusCode != 201 {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}
	})

	// Test 4: Get Games by Email
	t.Run("GetGamesByEmail", func(t *testing.T) {
		// Use query parameters for GET requests
		endpoint := fmt.Sprintf("/games/user/%s?email=%s&password=%s",
			testEmail, testEmail, testPassword)

		resp, body, err := makeRequest("GET", endpoint, nil)
		if err != nil {
			t.Fatalf("Failed to get games: %v", err)
		}

		fmt.Printf("Get Games Response (%d): %s\n", resp.StatusCode, body)

		if resp.StatusCode != 200 {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}
	})

	// Test 5: Unauthorized Access
	t.Run("UnauthorizedAccess", func(t *testing.T) {
		// Use query parameters for GET requests
		endpoint := fmt.Sprintf("/games/user/%s?email=%s&password=%s",
			testEmail, testEmail, "wrongpassword")

		resp, body, err := makeRequest("GET", endpoint, nil)
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}

		fmt.Printf("Unauthorized Access Response (%d): %s\n", resp.StatusCode, body)

		if resp.StatusCode != 403 {
			t.Errorf("Expected status 403, got %d", resp.StatusCode)
		}
	})

	// Test 6: Missing Email
	t.Run("MissingEmail", func(t *testing.T) {
		formData := url.Values{}
		formData.Set("password", testPassword)
		formData.Set("title", "Test Game")
		formData.Set("year", "2024")
		formData.Set("genre", "Test")
		formData.Set("platform", "PC")
		formData.Set("rating", "5.0")
		formData.Set("condition", "New")

		resp, body, err := makeRequest("POST", "/games", formData)
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}

		fmt.Printf("Missing Email Response (%d): %s\n", resp.StatusCode, body)

		if resp.StatusCode != 403 {
			t.Errorf("Expected status 403, got %d", resp.StatusCode)
		}
	})

	// Test 7: Missing Password
	t.Run("MissingPassword", func(t *testing.T) {
		formData := url.Values{}
		formData.Set("email", testEmail)
		formData.Set("title", "Test Game")
		formData.Set("year", "2024")
		formData.Set("genre", "Test")
		formData.Set("platform", "PC")
		formData.Set("rating", "5.0")
		formData.Set("condition", "New")

		resp, body, err := makeRequest("POST", "/games", formData)
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}

		fmt.Printf("Missing Password Response (%d): %s\n", resp.StatusCode, body)

		if resp.StatusCode != 403 {
			t.Errorf("Expected status 403, got %d", resp.StatusCode)
		}
	})
}

// Run this test separately if you want to test update/delete with a real game ID
func TestUpdateAndDelete(t *testing.T) {
	// Replace this with an actual game ID from your database
	gameID := "PUT_REAL_GAME_ID_HERE"

	if gameID == "PUT_REAL_GAME_ID_HERE" {
		t.Skip("Skipping update/delete tests - need real game ID")
	}

	// Test PATCH
	t.Run("PatchGame", func(t *testing.T) {
		formData := url.Values{}
		formData.Set("email", testEmail)
		formData.Set("password", testPassword)
		formData.Set("rating", "10.0")

		resp, body, err := makeRequest("PATCH", "/games/"+gameID, formData)
		if err != nil {
			t.Fatalf("Failed to patch game: %v", err)
		}

		fmt.Printf("Patch Game Response (%d): %s\n", resp.StatusCode, body)
	})

	// Test PUT
	t.Run("PutGame", func(t *testing.T) {
		formData := url.Values{}
		formData.Set("title", "Updated Game Title")
		formData.Set("year", "2024")
		formData.Set("genre", "RPG")
		formData.Set("platform", "PC")
		formData.Set("rating", "8.5")
		formData.Set("condition", "Excellent")
		formData.Set("email", testEmail)
		formData.Set("password", testPassword)

		resp, body, err := makeRequest("PUT", "/games/"+gameID, formData)
		if err != nil {
			t.Fatalf("Failed to update game: %v", err)
		}

		fmt.Printf("Put Game Response (%d): %s\n", resp.StatusCode, body)
	})

	// Test DELETE
	t.Run("DeleteGame", func(t *testing.T) {
		formData := url.Values{}
		formData.Set("email", testEmail)
		formData.Set("password", testPassword)

		resp, body, err := makeRequest("DELETE", "/games/"+gameID, formData)
		if err != nil {
			t.Fatalf("Failed to delete game: %v", err)
		}

		fmt.Printf("Delete Game Response (%d): %s\n", resp.StatusCode, body)
	})
}
