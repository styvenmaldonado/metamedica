package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// OTPServiceInterface defines the interface for managing one-time passwords (OTPs).
type OTPServiceInterface interface {
	// StoreOTP generates and stores an OTP for a user.
	StoreOTP(ctx context.Context, userID uuid.UUID, otp string, ttl time.Duration) (string, error)
	// VerifyAndConsumeOTP verifies and consumes an OTP.
	VerifyAndConsumeOTP(ctx context.Context, userID uuid.UUID, otp string) (string, error)
}
