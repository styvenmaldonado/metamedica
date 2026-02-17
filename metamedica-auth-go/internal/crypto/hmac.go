package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// Sign generates an HMAC-SHA256 signature for a given piece of data.
// The signature is returned as a hex-encoded string.
func Sign(data, key []byte) string {
	sum := SignBytes(data, key)
	return hex.EncodeToString(sum)
}

// SignBytes generates an HMAC-SHA256 signature and returns the raw bytes.
func SignBytes(data, key []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}

// Verify checks if a given signature is valid for the data and key.
// It uses a constant-time comparison to prevent timing attacks.
// Returns false if the signature is malformed or invalid.
func Verify(data []byte, signature string, key []byte) bool {
	// Decode the hex-encoded signature. If it's malformed, it's invalid.
	sig, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}

	// Create a new HMAC and compute the expected signature
	h := hmac.New(sha256.New, key)
	h.Write(data)
	expectedSignature := h.Sum(nil)

	// Compare the signatures in constant time
	return hmac.Equal(sig, expectedSignature)
}
