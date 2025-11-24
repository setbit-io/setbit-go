package setbit

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClient(t *testing.T) {
	t.Run("creates client with valid config", func(t *testing.T) {
		client, err := NewClient(Config{
			APIKey: "pk_test123",
			Tags: map[string]string{
				"env": "test",
			},
		})

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if client == nil {
			t.Fatal("expected client to be non-nil")
		}

		if client.apiKey != "pk_test123" {
			t.Errorf("expected api key 'pk_test123', got '%s'", client.apiKey)
		}
	})

	t.Run("returns error when API key is missing", func(t *testing.T) {
		_, err := NewClient(Config{})

		if err == nil {
			t.Fatal("expected error, got nil")
		}

		setbitErr, ok := err.(*Error)
		if !ok {
			t.Fatalf("expected *Error, got %T", err)
		}

		if setbitErr.Code != ErrCodeInvalidConfig {
			t.Errorf("expected error code %s, got %s", ErrCodeInvalidConfig, setbitErr.Code)
		}
	})
}

func TestEnabled(t *testing.T) {
	t.Run("returns true when flag is enabled", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/evaluate" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			resp := evaluateResponse{
				Enabled: true,
			}
			json.NewEncoder(w).Encode(resp)
		}))
		defer server.Close()

		client, _ := NewClient(Config{
			APIKey:  "pk_test",
			BaseURL: server.URL,
		})

		enabled := client.Enabled("test-flag", "user123", false)
		if !enabled {
			t.Error("expected flag to be enabled")
		}
	})

	t.Run("returns false when flag is disabled", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			resp := evaluateResponse{
				Enabled: false,
			}
			json.NewEncoder(w).Encode(resp)
		}))
		defer server.Close()

		client, _ := NewClient(Config{
			APIKey:  "pk_test",
			BaseURL: server.URL,
		})

		enabled := client.Enabled("test-flag", "user123", false)
		if enabled {
			t.Error("expected flag to be disabled")
		}
	})

	t.Run("returns default value when API fails", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		client, _ := NewClient(Config{
			APIKey:  "pk_test",
			BaseURL: server.URL,
		})

		// Should return default value (true) on API failure
		enabled := client.Enabled("test-flag", "user123", true)
		if !enabled {
			t.Error("expected default value true when API fails")
		}
	})

	t.Run("returns default on auth error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer server.Close()

		client, _ := NewClient(Config{
			APIKey:  "pk_invalid",
			BaseURL: server.URL,
		})

		enabled := client.Enabled("test-flag", "user123", false)
		if enabled {
			t.Error("expected default value false on auth error")
		}
	})
}

func TestVariant(t *testing.T) {
	t.Run("returns variant when flag is enabled", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			resp := evaluateResponse{
				Enabled: true,
				Variant: "variant_a",
			}
			json.NewEncoder(w).Encode(resp)
		}))
		defer server.Close()

		client, _ := NewClient(Config{
			APIKey:  "pk_test",
			BaseURL: server.URL,
		})

		variant := client.Variant("test-experiment", "user123", "control")
		if variant != "variant_a" {
			t.Errorf("expected variant 'variant_a', got '%s'", variant)
		}
	})

	t.Run("returns default when flag is disabled", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			resp := evaluateResponse{
				Enabled: false,
				Variant: "variant_a",
			}
			json.NewEncoder(w).Encode(resp)
		}))
		defer server.Close()

		client, _ := NewClient(Config{
			APIKey:  "pk_test",
			BaseURL: server.URL,
		})

		variant := client.Variant("test-experiment", "user123", "control")
		if variant != "control" {
			t.Errorf("expected default 'control', got '%s'", variant)
		}
	})

	t.Run("returns default value when API fails", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		client, _ := NewClient(Config{
			APIKey:  "pk_test",
			BaseURL: server.URL,
		})

		variant := client.Variant("test-experiment", "user123", "control")
		if variant != "control" {
			t.Errorf("expected default 'control', got '%s'", variant)
		}
	})
}

func TestTrack(t *testing.T) {
	t.Run("sends track request successfully", func(t *testing.T) {
		requestReceived := false
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/track" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			var req trackRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("failed to decode request: %v", err)
			}

			if req.EventName != "purchase" {
				t.Errorf("expected event name 'purchase', got '%s'", req.EventName)
			}

			if req.UserID != "user123" {
				t.Errorf("expected user ID 'user123', got '%s'", req.UserID)
			}

			requestReceived = true
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client, _ := NewClient(Config{
			APIKey:  "pk_test",
			BaseURL: server.URL,
		})

		client.Track("purchase", "user123", "", map[string]interface{}{
			"amount": 99.99,
		})

		if !requestReceived {
			t.Error("expected track request to be sent")
		}
	})

	t.Run("fails silently on API error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		client, _ := NewClient(Config{
			APIKey:  "pk_test",
			BaseURL: server.URL,
		})

		// Should not panic or return error
		client.Track("purchase", "user123", "", nil)
	})
}
