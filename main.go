package main

import (
	"fmt"
	"log"

	"github.com/nathannewyen/go-env-loader/env"
)

func main() {
	// Load environment variables from .env file
	err := env.Load(".env")
	if err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	// Validate required environment variables
	requiredKeys := env.RequiredKeys{"DATABASE_URL", "API_KEY"}
	missingKeys := env.Validate(requiredKeys)
	if len(missingKeys) > 0 {
		log.Printf("Warning: Missing env vars: %v", missingKeys)
	}

	// Get environment variables with different methods
	databaseURL := env.Get("DATABASE_URL")
	fmt.Printf("DATABASE_URL: %s\n", databaseURL)

	// Get with default value
	port := env.GetIntWithDefault("PORT", 8080)
	fmt.Printf("PORT: %d\n", port)

	// Get boolean with default
	debugMode := env.GetBoolWithDefault("DEBUG", false)
	fmt.Printf("DEBUG: %t\n", debugMode)

	// Check if a variable is set
	if env.IsSet("API_KEY") {
		fmt.Println("API_KEY is configured")
	}

	fmt.Println("Environment loaded successfully")
}
