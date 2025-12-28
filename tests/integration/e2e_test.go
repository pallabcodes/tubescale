package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

var testConfig = struct {
	GatewayURL      string
	UserService     string
	MetadataService string
	UploadService   string
}{
	GatewayURL:      "http://localhost:3000",
	UserService:     "http://localhost:3003",
	MetadataService: "http://localhost:3001",
	UploadService:   "http://localhost:3002",
}

func TestE2EFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 10 * time.Second}

	t.Run("HealthCheck", func(t *testing.T) {
		resp, err := client.Get(testConfig.GatewayURL + "/health")
		if err != nil {
			t.Fatalf("Health check failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Expected 200, got %d", resp.StatusCode)
		}
	})

	var accessToken string
	t.Run("RegisterAndLogin", func(t *testing.T) {
		email := fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
		payload, _ := json.Marshal(map[string]string{"email": email, "password": "password123"})

		req, _ := http.NewRequestWithContext(ctx, "POST", testConfig.UserService+"/auth/register", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, _ := client.Do(req)
		resp.Body.Close()

		req, _ = http.NewRequestWithContext(ctx, "POST", testConfig.UserService+"/auth/login", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, _ = client.Do(req)
		defer resp.Body.Close()

		var loginResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&loginResp)
		if token, ok := loginResp["token"].(string); ok {
			accessToken = token
		}
	})

	t.Run("RequestUpload", func(t *testing.T) {
		if accessToken == "" {
			t.Skip("No access token")
		}
		payload, _ := json.Marshal(map[string]interface{}{"filename": "test.mp4", "video_id": 1})
		req, _ := http.NewRequestWithContext(ctx, "POST", testConfig.UploadService+"/upload/request", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, _ := client.Do(req)
		defer resp.Body.Close()

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		if _, ok := result["upload_url"]; !ok {
			t.Fatal("Expected upload_url")
		}
	})
}
