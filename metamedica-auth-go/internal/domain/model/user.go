package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
)

const MaxRolesLimit = 10

const (
	UserStatusActive       = "active"
	UserStatusPendingSetup = "pending_setup"
	UserStatusDisabled     = "disabled"
)

// MFAFactor (Value Object)
type MFAFactor struct {
	Type               string `json:"type" dynamodbav:"Type"`
	SecretKeyEncrypted string `json:"-" dynamodbav:"SecretKeyEncrypted"`
	IsVerified         bool   `json:"is_verified" dynamodbav:"IsVerified"`
}

// User (Entidad Raíz del Agregado)
type User struct {
	// Identidad y Control
	ID                       uuid.UUID   `json:"id" dynamodbav:"ID"`
	TenantID                 uuid.UUID   `json:"tenant_id" dynamodbav:"TenantID"`
	LastName                 string      `json:"last_name" dynamodbav:"LastName"`
	FirstName                string      `json:"first_name" dynamodbav:"FirstName"`
	Email                    string      `json:"email" dynamodbav:"Email"`
	Image                    *string     `json:"image,omitempty" dynamodbav:"Image,omitempty"`
	IsEmailVerified          bool        `json:"is_email_verified" dynamodbav:"IsEmailVerified"`
	IsEnabled                bool        `json:"is_enabled" dynamodbav:"IsEnabled"`
	PasswordHash             string      `json:"-" dynamodbav:"PasswordHash"`
	IsSuperAdmin             bool        `json:"is_super_admin" dynamodbav:"IsSuperAdmin"`
	FHIRUserReference        string      `json:"fhir_user_reference,omitempty" dynamodbav:"FHIRUserReference,omitempty"`
	PrimaryOrgUnitReference  string      `json:"primary_org_unit_reference,omitempty" dynamodbav:"PrimaryOrgUnitReference,omitempty"`
	RoleIDs                  []uuid.UUID `json:"role_ids" dynamodbav:"RoleIDs,omitempty"`
	GroupIDs                 []uuid.UUID `json:"group_ids" dynamodbav:"GroupIDs,omitempty"`
	Status                   string      `json:"status" dynamodbav:"Status"`
	MFAFactors               []MFAFactor `json:"mfa_factors" dynamodbav:"MFAFactors,omitempty"`
	MFATempSecret            string      `json:"-" dynamodbav:"MFATempSecret,omitempty"`
	MFATempSecretExpiry      *time.Time  `json:"-" dynamodbav:"MFATempSecretExpiry,unixtime,omitempty"`
	LastLoginAt              time.Time   `json:"last_login_at,omitempty" dynamodbav:"LastLoginAt,unixtime,omitempty"`
	CreatedAt                time.Time   `json:"created_at" dynamodbav:"CreatedAt,unixtime"`
	UpdatedAt                time.Time   `json:"updated_at" dynamodbav:"UpdatedAt,unixtime"`
	PasswordSetupToken       string      `json:"-" dynamodbav:"PasswordSetupToken,omitempty"`
	PasswordSetupTokenExpiry *time.Time  `json:"-" dynamodbav:"PasswordSetupTokenExpiry,unixtime,omitempty"`
	PasswordResetToken       string      `json:"-" dynamodbav:"PasswordResetToken,omitempty"`
	PasswordResetTokenExpiry *time.Time  `json:"-" dynamodbav:"PasswordResetTokenExpiry,unixtime,omitempty"`
}

// CanAssignRole aplica la regla de negocio y devuelve un error tipificado.
func (u *User) CanAssignRole() *apperror.AppError {
	if len(u.RoleIDs) >= MaxRolesLimit {
		// Error de Dominio (DOM)
		return apperror.NewAppError(fmt.Errorf("user role limit exceeded (Max 10)"), apperror.ErrCodeUserRoleLimitExceeded)
	}
	return nil
}
