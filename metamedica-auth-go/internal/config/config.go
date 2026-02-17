package config

import (
	"fmt"
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

// Config holds the application's configuration.
type Config struct {
	// General Application Configuration
	AppEnv         string `envconfig:"APP_ENV" default:"development"`
	MasterTenantID string `envconfig:"MASTER_TENANT_ID" default:"d41680d2-432a-4a25-83e8-540700c25a4e"`

	// AWS Configuration
	AWSRegion   string `envconfig:"AWS_REGION" default:"us-east-1"`
	AWSEndpoint string `envconfig:"AWS_ENDPOINT"`

	// DynamoDB Configuration
	DynamoDBTableName string `envconfig:"DYNAMODB_TABLE_NAME"`

	// EventBridge Configuration
	EventBusName string `envconfig:"EVENT_BUS_NAME"`

	// Valkey (Redis) Configuration
	ValkeyAddr     string `envconfig:"VALKEY_ADDR" default:"localhost:6379"`
	ValkeyPassword string `envconfig:"VALKEY_PASSWORD"`
	ValkeyDB       int    `envconfig:"VALKEY_DB" default:"0"`

	// MFA Secret Encryption Key (must be 32 bytes for AES-256)
	MFASecretEncryptionKey string `envconfig:"MFA_SECRET_ENCRYPTION_KEY"`

	// Audit Log Signature Key (HMAC-SHA256, should be at least 32 bytes)
	AuditLogSignatureKey string `envconfig:"AUDIT_LOG_SIGNATURE_KEY"`

	// FHIR/SMART Configuration
	FHIRServerURL string `envconfig:"FHIR_SERVER_URL"`

	// JWT Configuration
	JWTSecret string `envconfig:"JWT_SECRET"`

	// Default SuperAdmin Configuration (Bootstrap)
	DefaultSuperAdminEmail    string `envconfig:"DEFAULT_SUPER_ADMIN_EMAIL"`
	DefaultSuperAdminPassword string `envconfig:"DEFAULT_SUPER_ADMIN_PASSWORD"`

	// Rate Limiter Configuration
	RateLimiterLogin  RateLimiterConfig `envconfig:"LOGIN"`
	RateLimiterToken  RateLimiterConfig `envconfig:"TOKEN"`
	RateLimiterGlobal RateLimiterConfig `envconfig:"GLOBAL"`

	// BFF Frontend URL
	BFFFrontendURL string `envconfig:"BFF_FRONTEND_URL"`

	// Trusted Proxies for Rate Limiting and IP resolution
	TrustedProxies []string `envconfig:"AUTH_TRUSTED_PROXIES"`

	// Token Expiration Configuration
	PasswordSetupTimeout time.Duration `envconfig:"PASSWORD_SETUP_TIMEOUT" default:"24h"`
	PasswordResetTimeout time.Duration `envconfig:"PASSWORD_RESET_TIMEOUT" default:"1h"`
}

// RateLimiterConfig holds the configuration for a rate limiter instance.
type RateLimiterConfig struct {
	Limit  int64         `envconfig:"LIMIT" default:"60"`
	Window time.Duration `envconfig:"WINDOW" default:"1m"`
}

// New loads the configuration from environment variables.
// It loads from a .env file if present.
func New() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	var cfg Config
	err := envconfig.Process("", &cfg)
	if err != nil {
		return nil, err
	}

	// Validate essential security keys
	if len(cfg.AuditLogSignatureKey) < 32 {
		return nil, fmt.Errorf("audit log signature key (AUDIT_LOG_SIGNATURE_KEY) must be at least 32 bytes long")
	}

	log.Println("Configuration loaded successfully")
	return &cfg, nil
}
