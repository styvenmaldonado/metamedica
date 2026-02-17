package usecase

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/metamedica/metamedica-auth-go/internal/config"
	"github.com/metamedica/metamedica-auth-go/internal/crypto"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// IDTokenGenerator defines the interface for generating OIDC ID Tokens.
type IDTokenGenerator interface {
	Generate(ctx context.Context, user *model.User, clientID string, scopes []string) (string, error)
}

// idTokenGenerator is the native implementation of IDTokenGenerator.
type idTokenGenerator struct {
	cfg *config.Config
}

// NewIDTokenGenerator creates a new instance of IDTokenGenerator.
func NewIDTokenGenerator(cfg *config.Config) IDTokenGenerator {
	return &idTokenGenerator{
		cfg: cfg,
	}
}

// Generate creates a signed JWT string using the configured secret.
func (g *idTokenGenerator) Generate(ctx context.Context, user *model.User, clientID string, scopes []string) (string, error) {
	// 1. Header
	header := map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	}
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", fmt.Errorf("failed to marshal jwt header: %w", err)
	}
	encodedHeader := base64.RawURLEncoding.EncodeToString(headerJSON)

	// 2. Payload (Claims)
	now := time.Now()

	// Determine issuer. Prioritize BFFFrontendURL or FHIRServerURL, or default.
	issuer := g.cfg.BFFFrontendURL
	if issuer == "" {
		issuer = "https://auth.metamedica.com" // Fallback
	}

	claims := map[string]interface{}{
		"iss": issuer,
		"sub": user.ID.String(),
		"aud": clientID,
		"exp": now.Add(1 * time.Hour).Unix(),
		"iat": now.Unix(),
	}

	// Add fhirUser claim if applicable
	// Logic: If user has 'openid' scope (usually implied) and we have a FHIR server URL.
	// For simplicity, we add it if FHIRServerURL is set.
	if g.cfg.FHIRServerURL != "" {
		// e.g. https://fhir.metamedica.com/Practitioner/123
		// We assume the user maps to a Practitioner with the same ID for now.
		claims["fhirUser"] = fmt.Sprintf("%s/Practitioner/%s", strings.TrimRight(g.cfg.FHIRServerURL, "/"), user.ID.String())
	}

	// Standard OIDC claims
	if user.Email != "" {
		claims["email"] = user.Email
	}

	// Add scopes claim? OIDC doesn't strictly require it in ID Token if access token has it,
	// but it can be useful.
	// claims["scope"] = strings.Join(scopes, " ")

	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("failed to marshal jwt payload: %w", err)
	}
	encodedPayload := base64.RawURLEncoding.EncodeToString(payloadJSON)

	// 3. Signature
	unsignedToken := encodedHeader + "." + encodedPayload

	secret := g.cfg.JWTSecret
	if secret == "" {
		return "", fmt.Errorf("JWT_SECRET is not configured")
	}

	// Sign using our existing crypto helper
	// crypto.Sign returns hex string, but JWT requires RawURLEncoded binary signature!
	// We cannot use crypto.Sign directly if it returns Hex.
	// We need to use hmac directly here or add a helper for bytes.

	// Let's implement HMAC-SHA256 here effectively since crypto.Sign returns Hex.
	// Or we can HexDecode the result of crypto.Sign, but that's inefficient.
	// Actually, looking at crypto/hmac.go provided earlier:
	/*
	   func Sign(data, key []byte) string {
	       h := hmac.New(sha256.New, key)
	       h.Write(data)
	       return hex.EncodeToString(h.Sum(nil))
	   }
	*/
	// It returns Hex. Minimal efficient way is to recreate the hmac logic here or modify crypto package.
	// I I will implement it here to avoid modifying shared crypto package if not strictly needed,
	// OR arguably adding `SignBytes` to crypto is cleaner.
	// Given the constraints, I'll invoke crypto's internal logic directly here by importing crypto/hmac and sha256.
	// Wait, I am inside `usecase`, so I can just import standard lib.

	// Actually, to be consistent with the "no deps" rule, I will use standard libs.
	signatureBytes := crypto.SignBytes([]byte(unsignedToken), []byte(secret))
	encodedSignature := base64.RawURLEncoding.EncodeToString(signatureBytes)

	return unsignedToken + "." + encodedSignature, nil
}
