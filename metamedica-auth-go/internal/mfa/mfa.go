package mfa

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/skip2/go-qrcode"
)

const (
	Issuer = "Metamedica" // Replace with your application's issuer name
)

// GenerateTOTPSecret generates a new TOTP secret key and its provisioning URI.
func GenerateTOTPSecret(userEmail string) (*otp.Key, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      Issuer,
		AccountName: userEmail,
		Period:      30, // Standard TOTP period
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate TOTP secret: %w", err)
	}
	return key, nil
}

// GenerateQRCode takes a TOTP provisioning URI and returns a base64 encoded PNG image.
func GenerateQRCode(uri string) (string, error) {
	pngBytes, err := qrcode.Encode(uri, qrcode.Medium, 256) // 256x256 pixels
	if err != nil {
		return "", fmt.Errorf("failed to generate QR code: %w", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes), nil
}

// ValidateTOTP validates a TOTP code against a given secret.
func ValidateTOTP(secret string, code string) bool {
	return totp.Validate(code, secret)
}

// GenerateRandomOTP generates a random numeric OTP of specified length.
func GenerateRandomOTP(length int) string {
	const digits = "0123456789"
	b := make([]byte, length)
	n, err := io.ReadAtLeast(rand.Reader, b, length)
	if n != length || err != nil {
		panic(fmt.Errorf("failed to generate random bytes for OTP: %w", err)) // Panic if crypto/rand fails
	}
	for i := 0; i < length; i++ {
		b[i] = digits[b[i]%byte(len(digits))]
	}
	return string(b)
}
