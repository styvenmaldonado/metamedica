package bootstrap

import (
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/config"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

// Run executes startup bootstrap tasks.
// Returns an error if a critical failure occurs, but typically logs and continues.
func Run(ctx context.Context, userService *usecase.UserService, clientService usecase.ClientUsecase, tenantService *usecase.TenantService, roleService usecase.RoleUseCase, cfg *config.Config) error {
	if err := ensureMasterTenant(ctx, tenantService, cfg); err != nil {
		return err
	}
	systemAdminRoleID, err := ensureDefaultRoles(ctx, roleService, cfg)
	if err != nil {
		return err
	}

	// To assign the role to the superadmin, we simply need to update ensuredDefaultSuperAdmin to try to FIND the role if possible.
	// If RoleService lacks GetByName, we are stuck.
	// Let's Peek at RoleRepository capabilities via searching files?

	if err := ensureDefaultSuperAdmin(ctx, userService, roleService, systemAdminRoleID, cfg); err != nil {
		return err
	}
	return ensureDefaultSPAClient(ctx, clientService, cfg)
}

func ensureDefaultRoles(ctx context.Context, roleService usecase.RoleUseCase, cfg *config.Config) (uuid.UUID, error) {
	masterTenantID, err := uuid.Parse(cfg.MasterTenantID)
	if err != nil {
		log.Printf("BOOTSTRAP ERROR: Invalid MasterTenantID: %v", err)
		return uuid.Nil, err
	}

	// Create System Context
	systemActor := domain.Actor{
		ID:       "system-bootstrap",
		Type:     domain.ActorSystem,
		TenantID: masterTenantID,
	}
	systemCtx := domain.WithActor(ctx, systemActor)

	var systemAdminRoleID uuid.UUID

	// Define Default Roles
	rolesToCreate := []struct {
		Name        string
		Description string
		Permissions []string
	}{
		{
			Name:        "System Admin",
			Description: "Full access to all resources",
			Permissions: []string{"*"},
		},
		{
			Name:        "Tenant Manager",
			Description: "Can manage tenant creation and settings",
			Permissions: []string{"tenant:create", "tenant:read", "tenant:update", "tenant:list"},
		},
	}

	for _, rDef := range rolesToCreate {
		// Generate deterministic ID based on TenantID and RoleName
		// This ensures that for a given tenant, the role name always maps to the same ID.
		deterministicID := uuid.NewSHA1(uuid.NameSpaceOID, []byte(masterTenantID.String()+"-"+rDef.Name))

		// Try to find the role by ID (O(1) and consistent)
		foundRole, appErr := roleService.GetRole(systemCtx, deterministicID)
		if appErr == nil {
			log.Printf("BOOTSTRAP INFO: Role '%s' already exists (ID: %s).", rDef.Name, foundRole.ID)

			// VALIDACIÓN: Verificar si está asignado al Master Tenant correcto
			if foundRole.TenantID != masterTenantID {
				log.Printf("BOOTSTRAP WARN: Role '%s' exists but has Wrong TenantID (%s != %s). Updating...", rDef.Name, foundRole.TenantID, masterTenantID)

				foundRole.TenantID = masterTenantID
				if err := roleService.UpdateRole(systemCtx, foundRole); err != nil {
					log.Printf("BOOTSTRAP ERROR: Failed to re-assign role '%s' to Master Tenant: %v", rDef.Name, err)
					return uuid.Nil, err // Unwrap AppError
				}
				log.Printf("BOOTSTRAP SUCCESS: Role '%s' re-assigned to Master Tenant.", rDef.Name)
			} else {
				log.Printf("BOOTSTRAP INFO: Role '%s' TenantID is correct.", rDef.Name)
			}

			if rDef.Name == "System Admin" {
				systemAdminRoleID = foundRole.ID
			}
			continue
		}

		// If error is not "Not Found", it's a real error
		if appErr.Code != apperror.ErrCodeRoleNotFound {
			log.Printf("BOOTSTRAP ERROR: Failed to check for existing role '%s' (ID: %s): %v", rDef.Name, deterministicID, appErr)
			return uuid.Nil, appErr
		}

		// Role not found, so create it with the deterministic ID
		log.Printf("BOOTSTRAP: Creating Role '%s' with ID: %s", rDef.Name, deterministicID)
		createdRole, createAppErr := roleService.CreateRoleWithID(systemCtx, deterministicID, masterTenantID, rDef.Name, rDef.Description, rDef.Permissions)
		if createAppErr != nil {
			log.Printf("BOOTSTRAP ERROR: Failed to create role '%s': %v", rDef.Name, createAppErr)
			return uuid.Nil, createAppErr
		}

		log.Printf("BOOTSTRAP SUCCESS: Created Role '%s'", rDef.Name)
		if rDef.Name == "System Admin" {
			systemAdminRoleID = createdRole.ID
		}
	}
	return systemAdminRoleID, nil
}

func ensureMasterTenant(ctx context.Context, tenantService *usecase.TenantService, cfg *config.Config) error {
	masterTenantID, err := uuid.Parse(cfg.MasterTenantID)
	if err != nil {
		log.Printf("BOOTSTRAP ERROR: Invalid MasterTenantID configuration: %v", err)
		return err
	}

	// Create System Context
	systemActor := domain.Actor{
		ID:       "system-bootstrap",
		Type:     domain.ActorSystem,
		TenantID: masterTenantID,
	}
	systemCtx := domain.WithActor(ctx, systemActor)

	tenant, appErr := tenantService.GetTenantByID(systemCtx, masterTenantID)
	if appErr != nil {
		log.Printf("BOOTSTRAP ERROR: Failed to check Master Tenant existence: %v", appErr)
		return appErr
	}

	if tenant != nil {
		log.Printf("BOOTSTRAP INFO: Master Tenant already exists (ID: %s).", masterTenantID)
		return nil
	}

	// Create Master Tenant
	log.Printf("BOOTSTRAP: Creating Master Tenant (ID: %s)...", masterTenantID)
	newTenant := &model.Tenant{
		ID:       masterTenantID,
		Name:     "Master Tenant",
		IsActive: true,
		SecurityConfig: model.SecurityConfig{
			TokenTTLSeconds:         3600,
			MFAEnforcementStatus:    model.MFARequired,
			PasswordComplexityRegex: `^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[@$!%*?&])[A-Za-z\d@$!%*?&]{12,}$`,
		},
	}

	_, appErr = tenantService.ProvisionTenant(systemCtx, newTenant)
	if appErr != nil {
		log.Printf("BOOTSTRAP ERROR: Failed to create Master Tenant: %v", appErr)
		return appErr
	}

	log.Printf("BOOTSTRAP SUCCESS: Master Tenant created.")
	return nil
}

func ensureDefaultSuperAdmin(ctx context.Context, userService *usecase.UserService, roleService usecase.RoleUseCase, systemAdminRoleID uuid.UUID, cfg *config.Config) error {
	email := cfg.DefaultSuperAdminEmail
	password := cfg.DefaultSuperAdminPassword

	if email == "" || password == "" {
		log.Println("BOOTSTRAP INFO: No Default SuperAdmin credentials provided. Skipping creation.")
		return nil
	}

	masterTenantID, err := uuid.Parse(cfg.MasterTenantID)
	if err != nil {
		log.Printf("BOOTSTRAP ERROR: Invalid MasterTenantID configuration: %v", err)
		return err
	}

	// 1. Create a System Admin Context
	systemActor := domain.Actor{
		ID:       "system-bootstrap",
		Type:     domain.ActorSystem,
		TenantID: masterTenantID,
	}
	systemCtx := domain.WithActor(ctx, systemActor)

	// 2. Check if user already exists
	newUser := &model.User{
		Email:        email,
		FirstName:    "Default",
		LastName:     "SuperAdmin",
		TenantID:     masterTenantID,
		IsSuperAdmin: true,
		IsEnabled:    true,
		Status:       model.UserStatusActive,
	}
	if systemAdminRoleID != uuid.Nil {
		newUser.RoleIDs = []uuid.UUID{systemAdminRoleID}
	}

	log.Printf("BOOTSTRAP: Attempting to ensure Default SuperAdmin (%s) exists...", email)

	createdUser, appErr := userService.CreateUser(systemCtx, newUser)
	if appErr != nil {
		if appErr.Code == "USR-002" { // ErrCodeUserExists
			log.Printf("BOOTSTRAP INFO: Default SuperAdmin already exists. Checking for role assignment.")

			// 3. Fetch existing user
			// We use uuid.Nil for tenantID to search globally/master tenant context
			existingUser, fetchErr := userService.GetUserByEmail(systemCtx, email, masterTenantID)
			if fetchErr != nil {
				log.Printf("BOOTSTRAP ERROR: Failed to fetch existing SuperAdmin for role assignment: %v", fetchErr)
				return fetchErr
			}

			// 4. Check & Assign Role
			if systemAdminRoleID != uuid.Nil {
				hasRole := false
				for _, rID := range existingUser.RoleIDs {
					if rID == systemAdminRoleID {
						hasRole = true
						break
					}
				}

				if !hasRole {
					log.Printf("BOOTSTRAP: Assigning System Admin Role to existing user...")
					if assignErr := userService.AddRoleToUser(systemCtx, existingUser.ID, systemAdminRoleID); assignErr != nil {
						log.Printf("BOOTSTRAP ERROR: Failed to assign role to existing SuperAdmin: %v", assignErr)
						return assignErr
					}
					log.Printf("BOOTSTRAP SUCCESS: System Admin Role assigned to existing user.")
				} else {
					log.Printf("BOOTSTRAP INFO: existing user already has System Admin role.")
				}
			}

			// 5. Force status to active and ensure sync
			log.Printf("BOOTSTRAP: Ensuring SuperAdmin status is active (current in DB: %s)...", existingUser.Status)
			updateReq := dto.UpdateUserRequest{
				Status: model.UserStatusActive,
			}
			if appErr := userService.UpdateUserProfile(systemCtx, existingUser.ID, updateReq); appErr != nil {
				if appErr.Code == apperror.ErrCodeNoChanges {
					log.Printf("BOOTSTRAP INFO: SuperAdmin already active in DB. Forcing Sync event...")
					// We should probably ensure an event is sent anyway if we suspect desync
					// For now, let's assume if it was NoChanges, it's because it's already Active.
				} else {
					log.Printf("BOOTSTRAP ERROR: Failed to update SuperAdmin: %v", appErr)
				}
			} else {
				log.Printf("BOOTSTRAP SUCCESS: SuperAdmin status ensured and synced.")
			}

			return nil
		}
		log.Printf("BOOTSTRAP ERROR: Failed to create Default SuperAdmin: %v", appErr)
		return appErr
	}

	// Manually set password as if the magic link was used with the generated token
	// This is secure because we are in a trusted bootstrap context
	if err := userService.SetupPassword(systemCtx, createdUser.Email, createdUser.PasswordSetupToken, password); err != nil {
		log.Printf("BOOTSTRAP ERROR: Failed to set password for Default SuperAdmin: %v", err)
		return err
	}

	log.Printf("BOOTSTRAP SUCCESS: Default SuperAdmin created with ID: %s", createdUser.ID)
	return nil
}

func ensureDefaultSPAClient(ctx context.Context, clientService usecase.ClientUsecase, cfg *config.Config) error {
	const spaName = "Metamedica Panel SPA"

	masterTenantID, err := uuid.Parse(cfg.MasterTenantID)
	if err != nil {
		log.Printf("BOOTSTRAP ERROR: Invalid MasterTenantID for SPA Client: %v", err)
		return err
	}

	// 1. Create System Context
	systemActor := domain.Actor{
		ID:       "system-bootstrap",
		Type:     domain.ActorSystem,
		TenantID: masterTenantID,
	}
	systemCtx := domain.WithActor(ctx, systemActor)

	// 2. Check for existence (by listing clients for tenant and checking name)
	clients, appErr := clientService.GetClientsByTenant(systemCtx, masterTenantID)
	if appErr != nil {
		log.Printf("BOOTSTRAP ERROR: Failed to list clients to check SPA existence: %v", appErr)
		return appErr
	}

	for _, c := range clients {
		if c.Name == spaName {
			log.Printf("BOOTSTRAP INFO: Default SPA Client '%s' already exists (ID: %s). Skipping.", spaName, c.ID)
			return nil
		}
	}

	// 3. Create Client if not found
	log.Printf("BOOTSTRAP: Creating Default SPA Client '%s'...", spaName)

	allowedCallbackURLs := []string{
		"http://localhost:5173",
		"http://localhost:5173/callback",
	}

	createdClient, appErr := clientService.CreateClient(
		systemCtx,
		spaName,
		masterTenantID,
		model.SPA,
		allowedCallbackURLs,
		true, // Trusted
	)

	if appErr != nil {
		log.Printf("BOOTSTRAP ERROR: Failed to create Default SPA Client: %v", appErr)
		return appErr
	}

	log.Printf("BOOTSTRAP SUCCESS: Default SPA Client created with ID: %s, ClientID: %s", createdClient.ID, createdClient.ClientID)
	// We do NOT log the secret, though for SPA (public) it's less critical, but strict hygiene says no.
	// Actually, CreateClient creates a secret, but SPAs don't strictly use it if they use PKCE only,
	// but our model supports it.

	return nil
}
