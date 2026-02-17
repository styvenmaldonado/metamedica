package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

type TokenReference struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	UserID    string    `json:"user_id"`
	IsRevoked bool      `json:"is_revoked"`
	ExpiresAt time.Time `json:"expires_at"`
	Scopes    []string  `json:"scopes"`
}

func init() {
	addr := os.Getenv("VALKEY_ADDR")
	password := os.Getenv("VALKEY_PASSWORD")

	if addr == "" {
		// Log a warning or panic depending on preference.
		// For Lambda cold starts, it's better to fail fast if config is missing.
		fmt.Println("WARNING: VALKEY_ADDR is not set")
	}

	rdb = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password, // no password set
		DB:       0,        // use default DB
	})
}

func Handler(ctx context.Context, request events.APIGatewayCustomAuthorizerRequest) (events.APIGatewayCustomAuthorizerResponse, error) {
	token := request.AuthorizationToken

	// Handle Bearer prefix if present
	if strings.HasPrefix(token, "Bearer ") {
		token = strings.TrimPrefix(token, "Bearer ")
	}

	if token == "" {
		return generatePolicy("user", "Deny", request.MethodArn, nil), errors.New("Unauthorized")
	}

	// 1. Get from Redis
	val, err := rdb.Get(ctx, "access_token:"+token).Result()
	if err == redis.Nil {
		// Key does not exist
		return generatePolicy("user", "Deny", request.MethodArn, nil), errors.New("Unauthorized")
	} else if err != nil {
		fmt.Printf("Redis error: %v\n", err)
		return generatePolicy("user", "Deny", request.MethodArn, nil), errors.New("Internal Server Error")
	}

	// 2. Unmarshal
	var tokenRef TokenReference
	if err := json.Unmarshal([]byte(val), &tokenRef); err != nil {
		fmt.Printf("Unmarshal error: %v\n", err)
		return generatePolicy("user", "Deny", request.MethodArn, nil), errors.New("Unauthorized")
	}

	// 3. Validate
	if tokenRef.IsRevoked {
		return generatePolicy("user", "Deny", request.MethodArn, nil), errors.New("Unauthorized")
	}

	if time.Now().After(tokenRef.ExpiresAt) {
		return generatePolicy("user", "Deny", request.MethodArn, nil), errors.New("Unauthorized")
	}

	// 4. Generate Allow Policy
	contextMap := map[string]interface{}{
		"tenant_id": tokenRef.TenantID,
		"user_id":   tokenRef.UserID,
		"scopes":    strings.Join(tokenRef.Scopes, ","),
	}

	return generatePolicy(tokenRef.UserID, "Allow", "*", contextMap), nil
}

func generatePolicy(principalId, effect, resource string, context map[string]interface{}) events.APIGatewayCustomAuthorizerResponse {
	authResponse := events.APIGatewayCustomAuthorizerResponse{PrincipalID: principalId}

	if effect != "" && resource != "" {
		authResponse.PolicyDocument = events.APIGatewayCustomAuthorizerPolicy{
			Version: "2012-10-17",
			Statement: []events.IAMPolicyStatement{
				{
					Action:   []string{"execute-api:Invoke"},
					Effect:   effect,
					Resource: []string{resource},
				},
			},
		}
	}
	authResponse.Context = context
	return authResponse
}
