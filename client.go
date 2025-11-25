// Package setbit provides a simple feature flag and A/B testing client for SetBit.
package setbit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

const (
	// DefaultBaseURL is the default API endpoint for SetBit
	DefaultBaseURL = "https://flags.setbit.io"
	// DefaultTimeout is the default HTTP client timeout
	DefaultTimeout = 5 * time.Second
)

// Client is the SetBit feature flag client
type Client struct {
	apiKey  string
	tags    map[string]string
	baseURL string
	client  *http.Client
	logger  *log.Logger
}

// Config holds configuration options for the SetBit client
type Config struct {
	// APIKey is your SetBit API key (required)
	APIKey string
	// Tags are key-value pairs for targeting (env, app, team, region, etc.)
	Tags map[string]string
	// BaseURL is the API endpoint (optional, defaults to https://flags.setbit.io)
	BaseURL string
	// HTTPClient is a custom HTTP client (optional)
	HTTPClient *http.Client
	// Logger is a custom logger (optional)
	Logger *log.Logger
}

// evaluateRequest represents the API request payload
type evaluateRequest struct {
	APIKey   string            `json:"apiKey"`
	UserID   string            `json:"userId"`
	Tags     map[string]string `json:"tags"`
	FlagName string            `json:"flagName"`
}

// evaluateResponse represents the API response
type evaluateResponse struct {
	Enabled bool   `json:"enabled"`
	Variant string `json:"variant,omitempty"`
}

// trackRequest represents the track API request payload
type trackRequest struct {
	APIKey    string                 `json:"apiKey"`
	UserID    string                 `json:"userId"`
	EventName string                 `json:"eventName"`
	FlagName  string                 `json:"flagName,omitempty"`
	Variant   string                 `json:"variant,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// TrackOptions holds optional parameters for tracking events
type TrackOptions struct {
	// FlagName is the flag to associate with this event
	FlagName string
	// Variant is the variant the user was assigned to (for A/B test attribution)
	Variant string
	// Metadata is additional event data
	Metadata map[string]interface{}
}

// NewClient creates a new SetBit client
//
// Example:
//
//	client := setbit.NewClient(setbit.Config{
//	    APIKey: "pk_your_api_key_here",
//	    Tags: map[string]string{
//	        "env": "production",
//	        "app": "web",
//	    },
//	})
func NewClient(config Config) (*Client, error) {
	if config.APIKey == "" {
		return nil, &Error{
			Code:    ErrCodeInvalidConfig,
			Message: "API key is required",
		}
	}

	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: DefaultTimeout,
		}
	}

	logger := config.Logger
	if logger == nil {
		logger = log.New(io.Discard, "", 0) // Silent by default
	}

	return &Client{
		apiKey:  config.APIKey,
		tags:    config.Tags,
		baseURL: baseURL,
		client:  httpClient,
		logger:  logger,
	}, nil
}

// Enabled checks if a flag is enabled
//
// Parameters:
//   - flagName: Name of the flag to check
//   - userID: User identifier (required for analytics and billing)
//   - defaultValue: Default value if flag not found or API fails
//
// Returns true if the flag is enabled, false otherwise.
// Fails open (returns defaultValue) if the API is unreachable.
//
// Example:
//
//	if client.Enabled("new-checkout", userID, false) {
//	    showNewCheckout()
//	}
func (c *Client) Enabled(flagName, userID string, defaultValue bool) bool {
	resp, err := c.evaluate(flagName, userID)
	if err != nil {
		c.logger.Printf("Failed to evaluate flag '%s': %v, returning default: %v", flagName, err, defaultValue)
		return defaultValue
	}

	return resp.Enabled
}

// Variant gets the variant for an A/B test experiment
//
// Parameters:
//   - flagName: Name of the experiment flag
//   - userID: User identifier (required)
//   - defaultVariant: Default variant if flag not found or API fails (e.g., "control")
//
// Returns the variant name (e.g., "control", "variant_a", "variant_b").
// Fails open (returns defaultVariant) if the API is unreachable.
//
// Example:
//
//	variant := client.Variant("pricing-experiment", userID, "control")
//	switch variant {
//	case "variant_a":
//	    showPrice99()
//	case "variant_b":
//	    showPrice149()
//	default:
//	    showPrice129()
//	}
func (c *Client) Variant(flagName, userID, defaultVariant string) string {
	resp, err := c.evaluate(flagName, userID)
	if err != nil {
		c.logger.Printf("Failed to get variant for '%s': %v, returning default: %s", flagName, err, defaultVariant)
		return defaultVariant
	}

	// If flag is disabled, return default
	if !resp.Enabled {
		return defaultVariant
	}

	if resp.Variant != "" {
		return resp.Variant
	}

	return defaultVariant
}

// Track tracks a conversion event
//
// Parameters:
//   - eventName: Name of the event (e.g., "purchase", "signup")
//   - userID: User identifier (required)
//   - opts: Optional tracking options (flagName, variant, metadata)
//
// Fails silently if tracking request fails (logs error but doesn't return error).
//
// Example:
//
//	variant := client.Variant("pricing-test", userID, "control")
//	// ... later when user converts ...
//	client.Track("purchase", userID, setbit.TrackOptions{
//	    FlagName: "pricing-test",
//	    Variant:  variant,
//	    Metadata: map[string]interface{}{
//	        "amount": 99.99,
//	        "currency": "USD",
//	    },
//	})
func (c *Client) Track(eventName, userID string, opts TrackOptions) {
	url := fmt.Sprintf("%s/v1/track", c.baseURL)

	payload := trackRequest{
		APIKey:    c.apiKey,
		UserID:    userID,
		EventName: eventName,
	}

	if opts.FlagName != "" {
		payload.FlagName = opts.FlagName
	}

	if opts.Variant != "" {
		payload.Variant = opts.Variant
	}

	if opts.Metadata != nil {
		payload.Metadata = opts.Metadata
	}

	body, err := json.Marshal(payload)
	if err != nil {
		c.logger.Printf("Failed to marshal track payload: %v", err)
		return
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		c.logger.Printf("Failed to create track request: %v", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		c.logger.Printf("Failed to track event '%s': %v", eventName, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		c.logger.Printf("Track API returned error status: %d", resp.StatusCode)
		return
	}

	c.logger.Printf("Tracked event '%s' for user '%s'", eventName, userID)
}

// evaluate makes the API call to evaluate a flag
func (c *Client) evaluate(flagName, userID string) (*evaluateResponse, error) {
	url := fmt.Sprintf("%s/v1/evaluate", c.baseURL)

	payload := evaluateRequest{
		APIKey:   c.apiKey,
		UserID:   userID,
		Tags:     c.tags,
		FlagName: flagName,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Handle authentication errors
	if resp.StatusCode == 401 {
		return nil, &Error{
			Code:    ErrCodeAuth,
			Message: "Invalid API key",
		}
	}

	// Handle other errors
	if resp.StatusCode >= 400 {
		return nil, &Error{
			Code:    ErrCodeAPI,
			Message: fmt.Sprintf("API returned status %d", resp.StatusCode),
		}
	}

	var result evaluateResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}
