// +build ignore

package main

import (
	"fmt"
	"log"

	"github.com/setbit-io/setbit-go"
)

func main() {
	// Initialize the client
	client, err := setbit.NewClient(setbit.Config{
		APIKey: "pk_your_api_key_here",
		Tags: map[string]string{
			"env": "production",
			"app": "web",
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Example user ID (required for all flag evaluations)
	userID := "user_123"

	// Example 1: Check a boolean flag
	fmt.Println("=== Boolean Flag ===")
	if client.Enabled("new-checkout", userID, false) {
		fmt.Println("✓ New checkout is enabled")
		// showNewCheckout()
	} else {
		fmt.Println("✗ New checkout is disabled, using old checkout")
		// showOldCheckout()
	}

	// Example 2: Percentage rollout flag
	fmt.Println("\n=== Rollout Flag ===")
	variant := client.Variant("new-api", userID, "control")
	if variant == "enabled" {
		fmt.Println("✓ User is in the rollout group, using new API")
		// useNewAPI()
	} else {
		fmt.Println("✗ User not in rollout group, using old API")
		// useOldAPI()
	}

	// Example 3: A/B test experiment
	fmt.Println("\n=== A/B Test Experiment ===")
	pricingVariant := client.Variant("pricing-experiment", userID, "control")
	switch pricingVariant {
	case "variant_a":
		fmt.Println("→ Showing pricing option A: $99")
		// showPrice99()
	case "variant_b":
		fmt.Println("→ Showing pricing option B: $149")
		// showPrice149()
	default:
		fmt.Println("→ Showing control pricing: $129")
		// showPrice129()
	}

	// Example 4: Track conversion events
	fmt.Println("\n=== Conversion Tracking ===")
	client.Track("purchase", userID, "pricing-experiment", map[string]interface{}{
		"amount":   99.99,
		"currency": "USD",
		"plan":     "starter",
	})
	fmt.Println("✓ Tracked purchase event")

	// Example 5: Track event without flag association
	client.Track("signup", userID, "", map[string]interface{}{
		"source": "organic",
	})
	fmt.Println("✓ Tracked signup event")
}
