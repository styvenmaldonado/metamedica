package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/metamedica/metamedica-auth-typesense/internal/domain"
	"github.com/typesense/typesense-go/typesense"
)

type UserEventHandler struct {
	client *typesense.Client
}

func NewUserEventHandler(client *typesense.Client) *UserEventHandler {
	return &UserEventHandler{client: client}
}

func (h *UserEventHandler) CanHandle(eventType string) bool {
	switch eventType {
	case "UserRegisteredEvent",
		"UserStatusChanged",
		"UserUpdated",
		"UserPasswordChangedEvent",
		"UserPasswordSetupCompletedEvent",
		"UserABACReferenceUpdatedEvent",
		"UserABACReferenceUpdated",
		"UserMFADeregisteredEvent",
		"UserMFADeregistered",
		"UserRoleAddedEvent",
		"UserRoleAdded",
		"UserRoleRemovedEvent",
		"UserRoleRemoved",
		"UserAddedToGroupEvent",
		"UserAddedToGroup",
		"UserGroupAdded",
		"UserRemovedFromGroupEvent",
		"UserRemovedFromGroup",
		"UserGroupRemoved",
		"UserMFAEnrolledEvent",
		"UserMFAEnrolled",
		"user.session.authorized":
		return true
	default:
		return false
	}
}

func (h *UserEventHandler) Handle(ctx context.Context, envelope domain.EventEnvelope) error {
	var user domain.User

	switch envelope.DetailType {
	case "UserRegisteredEvent":
		var detail domain.UserRegisteredEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err != nil {
			return fmt.Errorf("failed to unmarshal UserRegisteredEvent detail: %w", err)
		}
		user = detail.User
		return h.upsertUser(ctx, user)

	case "UserStatusChanged", "UserUpdated", "UserPasswordChangedEvent", "UserPasswordSetupCompletedEvent":
		if err := json.Unmarshal(envelope.Detail, &user); err != nil {
			return fmt.Errorf("failed to unmarshal %s detail: %w", envelope.DetailType, err)
		}
		return h.upsertUser(ctx, user)

	case "UserABACReferenceUpdatedEvent", "UserABACReferenceUpdated":
		// Handle both legacy detail wrap and full model sync
		var detail domain.UserABACReferenceUpdatedEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err == nil && detail.UserID != "" && detail.ABACRef != "" {
			return h.partialUpdate(ctx, detail.UserID, map[string]interface{}{"primary_org_unit_reference": detail.ABACRef})
		}
		// Fallback to full user sync if it's the model (Auth service sends full model)
		if err := json.Unmarshal(envelope.Detail, &user); err == nil && user.ID != "" {
			return h.upsertUser(ctx, user)
		}
		log.Printf("Warning: Failed to unmarshal ABAC update event payload, ignoring")
		return nil

	case "UserMFADeregisteredEvent", "UserMFADeregistered":
		// Handle both legacy detail wrap and full model sync
		var detail domain.UserMFAEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err == nil && detail.UserID != "" {
			return h.partialUpdate(ctx, detail.UserID, map[string]interface{}{"mfa_enabled": false})
		}
		// Fallback to full user sync if it's the model
		if err := json.Unmarshal(envelope.Detail, &user); err == nil {
			return h.upsertUser(ctx, user)
		}
		return fmt.Errorf("failed to unmarshal MFA deregistered event")

	case "UserMFAEnrolledEvent", "UserMFAEnrolled":
		// Handle both legacy detail wrap and full model sync
		var detail domain.UserMFAEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err == nil && detail.UserID != "" {
			return h.partialUpdate(ctx, detail.UserID, map[string]interface{}{"mfa_enabled": true})
		}
		// Fallback to full user sync if it's the model
		if err := json.Unmarshal(envelope.Detail, &user); err == nil {
			return h.upsertUser(ctx, user)
		}
		return fmt.Errorf("failed to unmarshal MFA enrolled event")

	case "UserRoleAddedEvent", "UserRoleAdded":
		// Handle both legacy detail wrap and full model sync
		var detail domain.UserRoleEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err == nil && detail.UserID != "" && detail.RoleID != "" {
			return h.updateListField(ctx, detail.UserID, "role_ids", detail.RoleID, true)
		}
		// Fallback to full user sync if it's the model
		if err := json.Unmarshal(envelope.Detail, &user); err == nil && user.ID != "" {
			return h.upsertUser(ctx, user)
		}
		return fmt.Errorf("failed to unmarshal UserRoleAdded event")

	case "UserRoleRemovedEvent", "UserRoleRemoved":
		// Handle both legacy detail wrap and full model sync
		var detail domain.UserRoleEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err == nil && detail.UserID != "" && detail.RoleID != "" {
			return h.updateListField(ctx, detail.UserID, "role_ids", detail.RoleID, false)
		}
		// Fallback to full user sync if it's the model
		if err := json.Unmarshal(envelope.Detail, &user); err == nil && user.ID != "" {
			return h.upsertUser(ctx, user)
		}
		return fmt.Errorf("failed to unmarshal UserRoleRemoved event")

	case "UserAddedToGroupEvent", "UserAddedToGroup", "UserGroupAdded":
		// Handle both legacy detail wrap and full model sync
		var detail domain.UserGroupEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err == nil && detail.UserID != "" && detail.GroupID != "" {
			return h.updateListField(ctx, detail.UserID, "group_ids", detail.GroupID, true)
		}
		// Fallback to full user sync if it's the model
		if err := json.Unmarshal(envelope.Detail, &user); err == nil && user.ID != "" {
			return h.upsertUser(ctx, user)
		}
		return fmt.Errorf("failed to unmarshal UserAddedToGroup event")

	case "UserRemovedFromGroupEvent", "UserRemovedFromGroup", "UserGroupRemoved":
		// Handle both legacy detail wrap and full model sync
		var detail domain.UserGroupEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err == nil && detail.UserID != "" && detail.GroupID != "" {
			return h.updateListField(ctx, detail.UserID, "group_ids", detail.GroupID, false)
		}
		// Fallback to full user sync if it's the model
		if err := json.Unmarshal(envelope.Detail, &user); err == nil && user.ID != "" {
			return h.upsertUser(ctx, user)
		}
		return fmt.Errorf("failed to unmarshal UserRemovedFromGroup event")

	case "user.session.authorized":
		var detail domain.UserSessionAuthorizedEventDetail
		if err := json.Unmarshal(envelope.Detail, &detail); err != nil {
			return fmt.Errorf("failed to unmarshal detail: %w", err)
		}
		return h.partialUpdate(ctx, detail.UserID, map[string]interface{}{"last_login_at": detail.Timestamp.Format(time.RFC3339)})

	default:
		return fmt.Errorf("unexpected event type for UserEventHandler: %s", envelope.DetailType)
	}
}

func (h *UserEventHandler) upsertUser(ctx context.Context, user domain.User) error {
	// Compute mfa_enabled if not explicitly set but factors exist
	mfaEnabled := user.MFAEnabled
	if !mfaEnabled {
		for _, f := range user.MFAFactors {
			if f.IsVerified {
				mfaEnabled = true
				break
			}
		}
	}

	userMap := map[string]interface{}{
		"id":                         user.ID,
		"email":                      user.Email,
		"first_name":                 user.FirstName,
		"last_name":                  user.LastName,
		"tenant_id":                  user.TenantID,
		"image":                      user.Image,
		"is_email_verified":          user.IsEmailVerified,
		"is_enabled":                 user.IsEnabled,
		"is_super_admin":             user.IsSuperAdmin,
		"fhir_user_reference":        user.FHIRUserReference,
		"primary_org_unit_reference": user.PrimaryOrgUnitReference,
		"status":                     user.Status,
		"mfa_enabled":                mfaEnabled,
		"role_ids":                   user.RoleIDs,
		"group_ids":                  user.GroupIDs,
		"last_login_at":              user.LastLoginAt.Format(time.RFC3339),
		"created_at":                 user.CreatedAt.Format(time.RFC3339),
		"updated_at":                 user.UpdatedAt.Format(time.RFC3339),
	}
	_, err := h.client.Collection("users").Documents().Upsert(ctx, userMap)
	if err != nil {
		return fmt.Errorf("failed to upsert user to typesense: %w", err)
	}
	log.Printf("Successfully upserted user %s", user.ID)
	return nil
}

func (h *UserEventHandler) partialUpdate(ctx context.Context, userID string, updateFields map[string]interface{}) error {
	_, err := h.client.Collection("users").Document(userID).Update(ctx, updateFields)
	if err != nil {
		return fmt.Errorf("failed to partial update user %s: %w", userID, err)
	}
	log.Printf("Successfully updated user %s with fields %v", userID, updateFields)
	return nil
}

func (h *UserEventHandler) updateListField(ctx context.Context, userID, fieldName, value string, add bool) error {
	// Fetch current document
	doc, err := h.client.Collection("users").Document(userID).Retrieve(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch user %s for list update: %w", userID, err)
	}

	// Parse current list
	var currentList []string
	if val, ok := doc[fieldName]; ok && val != nil {
		// Typesense returns []interface{}, need to convert
		if listInterface, ok := val.([]interface{}); ok {
			for _, item := range listInterface {
				if str, ok := item.(string); ok {
					currentList = append(currentList, str)
				}
			}
		}
	}

	// Modify list
	newList := make([]string, 0, len(currentList)+1)
	found := false
	for _, item := range currentList {
		if item == value {
			found = true
			if !add {
				continue // Skip to remove
			}
		}
		newList = append(newList, item)
	}
	if add && !found {
		newList = append(newList, value)
	}

	// Update document
	return h.partialUpdate(ctx, userID, map[string]interface{}{fieldName: newList})
}
