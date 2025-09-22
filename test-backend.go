package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type ApiResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func main() {
	baseURL := "http://localhost:8080"

	// Test health endpoint
	fmt.Println("Testing health endpoint...")
	healthResp, err := http.Get(baseURL + "/api/health")
	if err != nil {
		fmt.Printf("Health check failed: %v\n", err)
		return
	}
	defer healthResp.Body.Close()

	healthBody, _ := io.ReadAll(healthResp.Body)
	fmt.Printf("Health Status: %d\n", healthResp.StatusCode)
	fmt.Printf("Health Response: %s\n", string(healthBody))

	// Test login
	fmt.Println("\nTesting login endpoint...")
	loginReq := LoginRequest{
		Username: "testuser",
		Password: "testpass",
	}

	loginJSON, _ := json.Marshal(loginReq)
	loginResp, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", bytes.NewBuffer(loginJSON))
	if err != nil {
		fmt.Printf("Login request failed: %v\n", err)
		return
	}
	defer loginResp.Body.Close()

	loginBody, _ := io.ReadAll(loginResp.Body)
	var loginResult ApiResponse
	json.Unmarshal(loginBody, &loginResult)

	fmt.Printf("Login Status: %d\n", loginResp.StatusCode)
	fmt.Printf("Login Success: %v\n", loginResult.Success)
	if loginResult.Error != "" {
		fmt.Printf("Login Error: %s\n", loginResult.Error)
	}

	if loginResult.Success {
		// Test system stats with auth
		fmt.Println("\nTesting system stats endpoint...")
		statsReq, err := http.NewRequest("GET", baseURL+"/api/v1/system/stats", nil)
		if err != nil {
			fmt.Printf("Failed to create stats request: %v\n", err)
			return
		}

		// Extract token from login response
		if loginData, ok := loginResult.Data.(map[string]interface{}); ok {
			if token, ok := loginData["token"].(string); ok {
				statsReq.Header.Set("Authorization", "Bearer "+token)
			}
		}

		statsResp, err := http.DefaultClient.Do(statsReq)
		if err != nil {
			fmt.Printf("Stats request failed: %v\n", err)
			return
		}
		defer statsResp.Body.Close()

		statsBody, _ := io.ReadAll(statsResp.Body)
		fmt.Printf("Stats Status: %d\n", statsResp.StatusCode)
		fmt.Printf("Stats Response: %s\n", string(statsBody))
	}

	fmt.Println("\nBackend API test completed!")
}
