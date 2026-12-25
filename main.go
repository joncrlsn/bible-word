package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	// Validate the Parallel API key is available before starting
	if err := validateParallelKey(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}

	// Initialize the prompt template store
	prompts := NewPromptStore()

	// Setup HTTP routes
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			ServeUI(w, r)
			return
		}

		// Handle API routes
		if strings.HasPrefix(r.URL.Path, "/api/") {
			handleAPIRoutes(prompts, w, r)
			return
		}

		http.NotFound(w, r)
	})

	// Start server
	log.Println("Starting bible-word server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleAPIRoutes(prompts *PromptStore, w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// GET /api/v1/health
	if path == "/api/v1/health" {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"healthy"}`))
		return
	}

	// GET /api/v1/templates
	if path == "/api/v1/templates" {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		prompts.GetTemplates(w, r)
		return
	}

	// GET /api/v1/bible-structure
	if path == "/api/v1/bible-structure" {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		ServeBibleStructure(w, r)
		return
	}

	// POST /api/v1/prompt
	if path == "/api/v1/prompt" {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		GetPrompt(prompts, w, r)
		return
	}

	// POST /api/v1/ask
	if path == "/api/v1/ask" {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		AskParallel(prompts, w, r)
		return
	}

	http.Error(w, "API endpoint not found", http.StatusNotFound)
}

// isCloudRun detects if the app is running in Google Cloud Run
func isCloudRun() bool {
	// K_SERVICE is set in Cloud Run environment
	return os.Getenv("K_SERVICE") != ""
}

// getParallelKey retrieves the Parallel API key from environment or local file.
// In Cloud Run the key arrives as PARALLEL_API_KEY populated from Secret Manager
// via --update-secrets. Locally it falls back to a .parallel-api-key file.
func getParallelKey() (string, error) {
	// Check environment variable first (populated from Secret Manager in Cloud Run)
	if key := os.Getenv("PARALLEL_API_KEY"); key != "" {
		return strings.TrimSpace(key), nil
	}

	// Fall back to local file
	keyData, err := os.ReadFile(".parallel-api-key")
	if err != nil {
		return "", fmt.Errorf("failed to read API key from .parallel-api-key file: %w", err)
	}
	return strings.TrimSpace(string(keyData)), nil
}

// validateParallelKey validates that the Parallel API key is available
func validateParallelKey() error {
	if isCloudRun() {
		if os.Getenv("PARALLEL_API_KEY") == "" {
			return fmt.Errorf("PARALLEL_API_KEY environment variable not set (should be populated from Secret Manager)")
		}
		return nil
	}

	// Running locally - check for .parallel-api-key file
	if _, err := os.Stat(".parallel-api-key"); os.IsNotExist(err) {
		if os.Getenv("PARALLEL_API_KEY") == "" {
			return fmt.Errorf(".parallel-api-key file not found - please create this file with your Parallel API key (or set PARALLEL_API_KEY)")
		}
	}

	return nil
}

