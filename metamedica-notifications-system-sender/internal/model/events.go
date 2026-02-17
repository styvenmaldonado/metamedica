package model

import (
	"encoding/json"
	"time"
)

// EventBridgeEvent represents the structure of an event coming from EventBridge
type EventBridgeEvent struct {
	Source     string          `json:"source"`
	DetailType string          `json:"detail-type"`
	Detail     json.RawMessage `json:"detail"`
	Time       time.Time       `json:"time"`
	Region     string          `json:"region"`
}

// PasswordResetDetail represents the detail of a password reset request
type PasswordResetDetail struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Token  string `json:"token"`
}

// UserRegisteredDetail represents the detail of a user registration event
type UserRegisteredDetail struct {
	User struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
	PasswordSetupToken string `json:"password_setup_token"`
}
