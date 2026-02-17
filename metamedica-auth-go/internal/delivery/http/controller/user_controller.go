package controller

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

// UserController handles HTTP requests related to user management.
type UserController struct {
	userService  usecase.UserServiceInterface
	roleService  usecase.RoleUseCase
	groupService usecase.GroupService
}

// NewUserController creates a new UserController.
func NewUserController(userService usecase.UserServiceInterface, roleService usecase.RoleUseCase, groupService usecase.GroupService) *UserController {
	return &UserController{
		userService:  userService,
		roleService:  roleService,
		groupService: groupService,
	}
}

// CreateUser handles the creation of a new user.
func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid Tenant ID format"), apperror.ErrCodeValidation))
		return
	}

	user := &model.User{
		Email:     req.Email,
		TenantID:  tenantID,
		LastName:  req.LastName,
		FirstName: req.FirstName,
		// PasswordHash will be set by the usecase (PENDING_SETUP) and token generated
		IsEnabled:    true, // Default to enabled
		IsSuperAdmin: false,
		RoleIDs:      []uuid.UUID{},
		GroupIDs:     []uuid.UUID{},
		MFAFactors:   []model.MFAFactor{},
	}

	createdUser, appErr := c.userService.CreateUser(r.Context(), user)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	// Fetch roles and groups names for response
	roleMap := make(map[uuid.UUID]string)
	groupMap := make(map[uuid.UUID]string)
	// New users have no roles/groups usually, but good practice to keep consistent logic

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(mapUserToResponse(createdUser, roleMap, groupMap)); err != nil {
		log.Printf("Error encoding response for CreateUser: %v", err)
	}
}

// GetUser retrieves a user by ID.
func (c *UserController) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("User ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid user ID format"), apperror.ErrCodeValidation))
		return
	}

	user, appErr := c.userService.GetUserByID(r.Context(), userID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	// Fetch Roles
	roleMap := make(map[uuid.UUID]string)
	for _, roleID := range user.RoleIDs {
		// Use request context to propagate auth info, though role reading might require permissions
		// internal service calls usually bypass HTTP permissions but check tenant within service
		role, err := c.roleService.GetRole(r.Context(), roleID)
		if err == nil && role != nil {
			roleMap[roleID] = role.Name
		} else {
			// fallback/log? for now just ignore errors, name will be "Unknown Role"
			log.Printf("Failed to fetch role %s for user response: %v", roleID, err)
		}
	}

	// Fetch Groups
	groupMap := make(map[uuid.UUID]string)
	for _, groupID := range user.GroupIDs {
		group, err := c.groupService.GetGroup(r.Context(), user.TenantID, groupID)
		if err == nil && group != nil {
			groupMap[groupID] = group.Name
		} else {
			log.Printf("Failed to fetch group %s for user response: %v", groupID, err)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(mapUserToResponse(user, roleMap, groupMap)); err != nil {
		log.Printf("Error encoding response for GetUser: %v", err)
	}
}

// GetMe retrieves the profile of the currently authenticated user.
// It relies on a middleware to place the user's ID in the request context.
func (c *UserController) GetMe(w http.ResponseWriter, r *http.Request) {
	// The user ID should be added to the context by the authentication middleware.
	// We define a type for our context key to avoid collisions.
	type contextKey string
	const userIDKey contextKey = "userID"

	userID, ok := r.Context().Value(userIDKey).(uuid.UUID)
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Could not retrieve user identity from context"), apperror.ErrCodeInternal))
		return
	}

	user, appErr := c.userService.GetUserByID(r.Context(), userID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	// Fetch Roles
	roleMap := make(map[uuid.UUID]string)
	for _, roleID := range user.RoleIDs {
		role, err := c.roleService.GetRole(r.Context(), roleID)
		if err == nil && role != nil {
			roleMap[roleID] = role.Name
		}
	}

	// Fetch Groups
	groupMap := make(map[uuid.UUID]string)
	for _, groupID := range user.GroupIDs {
		group, err := c.groupService.GetGroup(r.Context(), user.TenantID, groupID)
		if err == nil && group != nil {
			groupMap[groupID] = group.Name
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(mapUserToResponse(user, roleMap, groupMap)); err != nil {
		log.Printf("Error encoding response for GetMe: %v", err)
	}
}

// ChangeUserStatus handles activating or deactivating a user.
func (c *UserController) ChangeUserStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("User ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid user ID format"), apperror.ErrCodeValidation))
		return
	}

	var req dto.ChangeUserStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.userService.ChangeUserStatus(r.Context(), userID, req.IsEnabled)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// UpdateUserABACReference handles updating the PrimaryOrgUnitReference for a user.
func (c *UserController) UpdateUserABACReference(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("User ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid user ID format"), apperror.ErrCodeValidation))
		return
	}

	var req dto.UpdateUserABACReferenceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.userService.UpdateUserABACReference(r.Context(), userID, req.Reference)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// RequestPasswordReset handles requests for password reset.
func (c *UserController) RequestPasswordReset(w http.ResponseWriter, r *http.Request) {
	var req dto.RequestPasswordResetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.userService.RequestPasswordReset(r.Context(), req.Email)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

// CompletePasswordReset handles completing the password reset process.
func (c *UserController) CompletePasswordReset(w http.ResponseWriter, r *http.Request) {
	var req dto.CompletePasswordResetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	// Map OTP to Token for now if DTO not updated, or use Token if updated.
	// Assuming DTO update in parallel or next.
	token := req.Token
	if token == "" {
		token = req.OTP // Fallback if still using OTP field name in JSON
	}

	appErr := c.userService.CompletePasswordReset(r.Context(), req.Email, token, req.NewPassword)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// InitiateMFAEnrollment handles initiating the MFA enrollment process.
func (c *UserController) InitiateMFAEnrollment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("User ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid user ID format"), apperror.ErrCodeValidation))
		return
	}

	response, appErr := c.userService.InitiateMFAEnrollment(r.Context(), userID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response for InitiateMFAEnrollment: %v", err)
	}
}

// CompleteMFAEnrollment handles completing the MFA enrollment process.
func (c *UserController) CompleteMFAEnrollment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("User ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid user ID format"), apperror.ErrCodeValidation))
		return
	}

	var req dto.CompleteMFAEnrollmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.userService.CompleteMFAEnrollment(r.Context(), userID, &req)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeregisterMFA handles deregistering an MFA factor for a user.
func (c *UserController) DeregisterMFA(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("User ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid user ID format"), apperror.ErrCodeValidation))
		return
	}
	mfaType, ok := vars["type"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("MFA type not found in URL"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.userService.DeregisterMFA(r.Context(), userID, mfaType)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// UpdateUser handles updating a user's profile information.
func (c *UserController) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("User ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid user ID format"), apperror.ErrCodeValidation))
		return
	}

	var req dto.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.userService.UpdateUserProfile(r.Context(), userID, req)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// AddRoleToUser handles assigning a role to a user.
func (c *UserController) AddRoleToUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("User ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid user ID format"), apperror.ErrCodeValidation))
		return
	}

	var req dto.RoleAssignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.userService.AddRoleToUser(r.Context(), userID, req.RoleID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// RemoveRoleFromUser handles removing a role from a user.
func (c *UserController) RemoveRoleFromUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("User ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	roleIDStr, ok := vars["roleId"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Role ID not found in URL"), apperror.ErrCodeValidation))
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid user ID format"), apperror.ErrCodeValidation))
		return
	}
	roleID, err := uuid.Parse(roleIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid role ID format"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.userService.RemoveRoleFromUser(r.Context(), userID, roleID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// AddUserToGroup handles assigning a group to a user.
func (c *UserController) AddUserToGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("User ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid user ID format"), apperror.ErrCodeValidation))
		return
	}

	var req dto.GroupAssignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.userService.AddUserToGroup(r.Context(), userID, req.GroupID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// RemoveUserFromGroup handles removing a group from a user.
func (c *UserController) RemoveUserFromGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr, ok := vars["id"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("User ID not found in URL"), apperror.ErrCodeValidation))
		return
	}
	groupIDStr, ok := vars["groupId"]
	if !ok {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Group ID not found in URL"), apperror.ErrCodeValidation))
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid user ID format"), apperror.ErrCodeValidation))
		return
	}
	groupID, err := uuid.Parse(groupIDStr)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid group ID format"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.userService.RemoveUserFromGroup(r.Context(), userID, groupID)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// SetupPassword handles setting up the password via magic link.
func (c *UserController) SetupPassword(w http.ResponseWriter, r *http.Request) {
	var req dto.SetupPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid request body"), apperror.ErrCodeValidation))
		return
	}

	appErr := c.userService.SetupPassword(r.Context(), req.Email, req.Token, req.NewPassword)
	if appErr != nil {
		apperror.RespondWithError(w, appErr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
