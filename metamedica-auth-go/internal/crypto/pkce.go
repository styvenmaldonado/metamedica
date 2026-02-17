package crypto

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
)

// ValidatePKCE checks if the code_verifier matches the code_challenge using the S256 method.
func ValidatePKCE(codeVerifier, codeChallenge, codeChallengeMethod string) bool {
	// For security reasons, this implementation only supports the S256 challenge method,
	// which is the most common and recommended method.
	if codeChallengeMethod != "S256" {
		return false
	}

	hasher := sha256.New()
	hasher.Write([]byte(codeVerifier))
	hashedVerifier := base64.RawURLEncoding.EncodeToString(hasher.Sum(nil))

	// Use constant-time comparison to prevent timing attacks.
	return subtle.ConstantTimeCompare([]byte(hashedVerifier), []byte(codeChallenge)) == 1
}
