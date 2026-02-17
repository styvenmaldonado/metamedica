package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/metamedica/metamedica-lambda-authorizer/internal/handler"
)

func main() {
	// Ensure VALKEY_ADDR is set or default for local dev
	if os.Getenv("VALKEY_ADDR") == "" {
		os.Setenv("VALKEY_ADDR", "localhost:6379")
	}

	http.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		var token string

		// Try Query Param first (easier for manual testing/simulators)
		token = r.URL.Query().Get("token")

		// Fallback to Header
		if token == "" {
			token = r.Header.Get("Authorization")
		}

		log.Printf("Received authorize request. Token length: %d", len(token))

		// Create Lambda Request Event
		event := events.APIGatewayCustomAuthorizerRequest{
			Type:               "TOKEN",
			AuthorizationToken: token,
			MethodArn:          "arn:aws:execute-api:us-east-1:123456789012:api-id/dev/GET/resource", // Mock ARN
		}

		// Invoke Handler
		resp, err := handler.Handler(context.Background(), event)

		w.Header().Set("Content-Type", "application/json")

		if err != nil {
			log.Printf("Authorizer Error: %v", err)
			// Return 401/403 but also the body if possible, or just the error
			// The simulated environment might expect the JSON response with 'Deny' logic too.
			// The handler returns a response AND an error. Let's send the response if it exists (it usually has the Deny policy).
			w.WriteHeader(http.StatusUnauthorized) // Or 403
		} else {
			// Check if Effect is Deny
			isDeny := false
			if resp.PolicyDocument.Statement != nil {
				for _, stmt := range resp.PolicyDocument.Statement {
					if stmt.Effect == "Deny" {
						isDeny = true
						break
					}
				}
			}

			if isDeny {
				w.WriteHeader(http.StatusForbidden)
			} else {
				w.WriteHeader(http.StatusOK)
			}
		}

		json.NewEncoder(w).Encode(resp)
	})

	port := "3002"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	log.Printf("Starting Local Authorizer Server on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
