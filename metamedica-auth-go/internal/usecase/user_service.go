package usecase

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/crypto"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/domain"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/mfa" // Import the mfa package
	"github.com/metamedica/metamedica-auth-go/internal/repository"
	"golang.org/x/crypto/bcrypt" // For password hashing
)

// UserService is the application service for User-related operations.
type UserService struct {
	uowFactory      repository.UnitOfWorkFactory
	authCodeService AuthorizationCodeServiceInterface
	otpService      OTPServiceInterface
	eventPublisher  EventPublisher
	cryptoUtil      *crypto.CryptoUtil
	auditor         LogAuditorService
	permissionCache repository.PermissionCacheRepository
	tokenService    TokenService // Injected dependency
	masterTenantID  string
	setupTimeout    time.Duration
	resetTimeout    time.Duration
}

// NewUserService creates a new instance of UserService.
func NewUserService(uowFactory repository.UnitOfWorkFactory, authCodeService AuthorizationCodeServiceInterface, otpService OTPServiceInterface, eventPublisher EventPublisher, cryptoUtil *crypto.CryptoUtil, auditor LogAuditorService, permissionCache repository.PermissionCacheRepository, tokenService TokenService, masterTenantID string, setupTimeout, resetTimeout time.Duration) *UserService {
	return &UserService{
		uowFactory:      uowFactory,
		authCodeService: authCodeService,
		otpService:      otpService,
		eventPublisher:  eventPublisher,
		cryptoUtil:      cryptoUtil,
		auditor:         auditor,
		permissionCache: permissionCache,
		tokenService:    tokenService,
		masterTenantID:  masterTenantID,
		setupTimeout:    setupTimeout,
		resetTimeout:    resetTimeout,
	}
}

// CreateUser handles user creation, generating a magic link token instead of setting a password immediately.
func (s *UserService) CreateUser(ctx context.Context, user *model.User) (createdUser *model.User, appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWStart)
		return
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWStart)
		return nil, appErr
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	// Security: Enforce Strict Multi-Tenancy & Master Tenant Rules
	actor := domain.GetActorFromContext(ctx)

	if actor.TenantID.String() == s.masterTenantID {
		// Master Tenant Admin: Can create users in any tenant
		if user.TenantID == uuid.Nil {
			appErr = apperror.NewAppError(fmt.Errorf("tenantID is required for global admins"), apperror.ErrCodeValidation)
			return nil, appErr
		}
		// If creating a user in the Master Tenant, allow IsSuperAdmin assignment
		if user.TenantID.String() == s.masterTenantID {
			// user.IsSuperAdmin is trusted from input (or defaulted)
		} else {
			// Creating user in another tenant -> cannot be SuperAdmin
			user.IsSuperAdmin = false
		}
	} else {
		// Regular Tenant Admin: MUST create user in their own tenant
		if user.TenantID != uuid.Nil && user.TenantID != actor.TenantID {
			appErr = apperror.NewAppError(fmt.Errorf("forbidden: cannot create user in another tenant"), apperror.ErrCodeForbidden)
			return nil, appErr
		}
		// Enforce TenantID match
		user.TenantID = actor.TenantID
		// Never allow SuperAdmin creation
		user.IsSuperAdmin = false
	}

	// Validate Tenant Existence
	// Note: We need a TenantService or Repository here, currently we only have UoW for Users/Roles.
	// Assuming referential integrity or future check. For strict compliance, we should check existence.
	// uow.Tenants().GetByID... (if available)

	// Check if email already exists across all tenants
	existingUser, err := uow.Users().GetByEmail(txCtx, user.Email, uuid.Nil)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return nil, appErr
	}
	if existingUser != nil {
		appErr = apperror.NewAppError(fmt.Errorf("user with email %s already exists", user.Email), apperror.ErrCodeUserExists)
		return nil, appErr
	}

	// Generate Password Setup Token
	token, err := crypto.GenerateRandomString(32)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeInternal)
		return nil, appErr
	}
	expiry := time.Now().UTC().Add(s.setupTimeout)
	user.PasswordSetupToken = token
	user.PasswordSetupTokenExpiry = &expiry
	user.PasswordHash = "PENDING_SETUP"
	user.ID = uuid.New() // Ensure ID is set for new user

	// Set new fields
	now := time.Now().UTC()
	if user.Status == "" {
		user.Status = model.UserStatusPendingSetup
	}
	user.IsEmailVerified = false
	user.CreatedAt = now
	user.UpdatedAt = now

	// Save user
	if saveErr := uow.Users().Save(txCtx, user); saveErr != nil {
		appErr = apperror.NewAppError(saveErr, apperror.ErrCodeDBSave)
		return nil, appErr
	}

	// Publish UserRegisteredEvent
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"UserRegisteredEvent",
		map[string]interface{}{
			"user":                 user,
			"password_setup_token": token,
		},
	); appErr != nil {
		return nil, appErr
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		appErr = apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
		return nil, appErr
	}

	// actor is already defined at start of function
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.UserCreated).
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"email": user.Email, "status": user.Status}).
		Record()

	return user, nil
}

// SetupPassword verifies the setup token and sets the user's password.
func (s *UserService) SetupPassword(ctx context.Context, email, token, newPassword string) *apperror.AppError {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if err != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	// 1. Get User by Email (Global search allowed for this specific flow? or strictly tenant scoped?)
	// The link has email. We can search by email globally to find the user since we might not know tenant ID from the link context easily
	// without encoding it. But wait, `GetByEmail` requires tenantID or strict global permission.
	// Ideally the link should contain tenantID too, or we search globally since token is unique enough combined with email.
	// Let's assume for this specific dev feature we can search globally by email to find the user.
	// However, `GetByEmail` implementation restricts global search.
	// Let's iterate over tenants? No, inefficient.
	// We should probably pass tenantID in the link or relax the check for this specific system operation.
	// Better: Allow `GetByEmail` with `uuid.Nil` IF we are in this specific flow. But `GetByEmail` enforces security.

	// Alternative: We must modify `GetByEmail` or use a lower-level repo method if we want to bypass the service-level security check
	// that depends on the context actor.
	// Since this is a public endpoint (user clicking link), the context actor is likely anonymous.
	// Let's use `uow.Users().GetByEmail` DIRECTLY (Repository layer), skipping the Service layer security check `s.GetUserByEmail` would do.
	// Repository `GetByEmail` (DynamoDBUserRepository) allows `uuid.Nil` for global search.

	user, err := uow.Users().GetByEmail(txCtx, email, uuid.Nil)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if user == nil {
		return apperror.NewAppError(fmt.Errorf("user not found"), apperror.ErrCodeUserNotFound)
	}

	// 2. Refresh User data to ensure we have latest (although we just got it)

	// 3. Verify Token
	if user.PasswordSetupToken != token {
		return apperror.NewAppError(fmt.Errorf("invalid token"), apperror.ErrCodeInvalidToken)
	}
	if user.PasswordSetupTokenExpiry == nil || user.PasswordSetupTokenExpiry.Before(time.Now().UTC()) {
		return apperror.NewAppError(fmt.Errorf("token expired"), apperror.ErrCodeTokenExpired)
	}

	// 4. Hash Password
	hashedPassword, hashErr := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if hashErr != nil {
		return apperror.NewAppError(hashErr, apperror.ErrCodePasswordHash)
	}
	user.PasswordHash = string(hashedPassword)

	// 5. Clear Token and Verify Email
	user.PasswordSetupToken = ""
	user.PasswordSetupTokenExpiry = nil
	user.IsEmailVerified = true // Implicitly verified by clicking the link sent to email (or printed)
	user.Status = model.UserStatusActive
	user.UpdatedAt = time.Now().UTC()

	if saveErr := uow.Users().Save(txCtx, user); saveErr != nil {
		return apperror.NewAppError(saveErr, apperror.ErrCodeDBSave)
	}

	// Publish Event
	if appErr := s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"UserPasswordChangedEvent", // Reuse existing event
		user,
	); appErr != nil {
		return appErr
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		return apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
	}

	// Audit Log requires TenantID. Use user's tenant ID.
	// Context might be background or specific, but we can't rely on it for actor.
	// We log as "SYSTEM" or "Anonymous" with action "UserSetupPassword"
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor("system", "SYSTEM"). // or "anonymous"
		WithAction(model.UserPasswordChanged).
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"method": "magic_link"}).
		Record()

	return nil
}

// GetUserByID retrieves a user by their ID.
func (s *UserService) GetUserByID(ctx context.Context, userID uuid.UUID) (*model.User, *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if err != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if user == nil {
		return nil, apperror.NewAppError(fmt.Errorf("user with id %s not found", userID), apperror.ErrCodeUserNotFound)
	}

	return user, nil
}

// GetUserByEmail retrieves a user by their email. Use uuid.Nil for tenantID to search globally (restricted to system/master tenant).
func (s *UserService) GetUserByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*model.User, *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() { _ = uow.Rollback(txCtx) }()

	// Security Check: To search globally (tenantID=Nil), caller must be System or Master Tenant
	if tenantID == uuid.Nil {
		actor := domain.GetActorFromContext(ctx)
		if actor.Type != domain.ActorSystem && actor.TenantID.String() != s.masterTenantID {
			return nil, apperror.NewAppError(fmt.Errorf("global search forbidden"), apperror.ErrCodeForbidden)
		}
	}

	user, err := uow.Users().GetByEmail(txCtx, email, tenantID)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if user == nil {
		return nil, apperror.NewAppError(fmt.Errorf("user with email %s not found", email), apperror.ErrCodeUserNotFound)
	}

	return user, nil
}

// Authenticate handles user authentication.
func (s *UserService) Authenticate(ctx context.Context, email, password string, otp *string) (*model.User, *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if err != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	time.Sleep(1 * time.Second) // Mitigate timing attacks

	// Since emails are unique, we can get a single user.
	// We pass uuid.Nil as tenantID to search globally, as we don't know the tenant at login.
	user, err := uow.Users().GetByEmail(txCtx, email, uuid.Nil)

	if err != nil {
		// Log the actual error for debugging but return a generic auth error.
		log.Printf("Error fetching user by email %s: %v", email, err)
		return nil, apperror.NewAppError(fmt.Errorf("error during authentication"), apperror.ErrCodeAuth)
	}

	// Check if user exists
	if user == nil {
		return nil, apperror.NewAppError(fmt.Errorf("invalid credentials"), apperror.ErrCodeInvalidCredentials)
	}

	// Compare password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		// Passwords don't match
		return nil, apperror.NewAppError(fmt.Errorf("invalid credentials"), apperror.ErrCodeInvalidCredentials)
	}

	// Check if user is enabled - ONLY after verifying credentials to prevent enumeration
	if !user.IsEnabled {
		return nil, apperror.NewAppError(fmt.Errorf("user account is deactivated"), apperror.ErrCodeUserDeactivated)
	}

	// If we are here, the user is authenticated
	authenticatedUser := user

	// Fetch Tenant to check security policy
	tenant, err := uow.Tenants().GetByID(txCtx, user.TenantID)
	if err != nil {
		log.Printf("Error fetching tenant %s for user %s: %v", user.TenantID, user.ID, err)
		return nil, apperror.NewAppError(fmt.Errorf("error checking tenant policy"), apperror.ErrCodeInternal)
	}
	if tenant == nil {
		return nil, apperror.NewAppError(fmt.Errorf("tenant not found"), apperror.ErrCodeTenantNotFound)
	}

	// MFA Logic
	shouldChallengeMFA := false

	// 1. Check if MFA is enforced by Tenant
	if tenant.SecurityConfig.MFAEnforcementStatus == model.MFARequired {
		if len(authenticatedUser.MFAFactors) == 0 {
			// Enforced but not enrolled -> Require Enrollment
			return authenticatedUser, apperror.NewAppError(fmt.Errorf("mfa enrollment required"), apperror.ErrCodeMFAEnrollmentRequired)
		}
		shouldChallengeMFA = true
	} else {
		// 2. If not enforced, check if user has opted-in (OPTIONAL or default behavior)
		// Note: If MFAEnforcementStatus is OFF, we might technically want to skip this,
		// but typically if a user has enrolled, they expect protection.
		// We'll respect enrollment if present.
		if len(authenticatedUser.MFAFactors) > 0 {
			shouldChallengeMFA = true
		}
	}

	if shouldChallengeMFA {
		actor := domain.GetActorFromContext(ctx)
		s.auditor.NewLogEntry(ctx).
			WithTenant(authenticatedUser.TenantID.String()).
			WithActor(actor.ID, actor.Type).
			WithAction(model.UserMfaChallenge).
			WithTarget(authenticatedUser.ID.String(), "User").
			WithSourceIP(domain.GetSourceIPFromContext(ctx)).
			WithDetails(map[string]interface{}{"mfa_required": true}).
			Record()

		if otp == nil {
			return authenticatedUser, apperror.NewAppError(fmt.Errorf("mfa required"), apperror.ErrCodeMFA)
		}
		mfaVerified := false
		for _, factor := range authenticatedUser.MFAFactors {
			if factor.Type == "TOTP" && factor.IsVerified {
				decryptedSecret, decryptErr := s.cryptoUtil.Decrypt(factor.SecretKeyEncrypted)
				if decryptErr != nil {
					return nil, apperror.NewAppError(fmt.Errorf("failed to decrypt mfa secret: %w", decryptErr), apperror.ErrCodeInternal)
				}
				if mfa.ValidateTOTP(decryptedSecret, *otp) {
					mfaVerified = true
					break
				}
			}
		}
		if !mfaVerified {
			return nil, apperror.NewAppError(fmt.Errorf("invalid mfa code"), apperror.ErrCodeInvalidMFAVerificationCode)
		}
	}

	authenticatedUser.LastLoginAt = time.Now()
	if updateErr := uow.Users().UpdateLastLogin(txCtx, authenticatedUser.ID); updateErr != nil {
		log.Printf("Warning: Failed to update last login for user %s: %v", authenticatedUser.ID, updateErr)
		// Don't fail auth for this, but log it.
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		return nil, apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
	}

	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(authenticatedUser.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.UserLoginSuccess).
		WithTarget(authenticatedUser.ID.String(), "User").
		WithSourceIP(domain.GetSourceIPFromContext(ctx)).
		Record()

	return authenticatedUser, nil
}

// ChangeUserStatus changes the enabled status of a user.
func (s *UserService) ChangeUserStatus(ctx context.Context, userID uuid.UUID, enable bool) (appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if user == nil {
		appErr = apperror.NewAppError(fmt.Errorf("user with id %s not found", userID), apperror.ErrCodeUserNotFound)
		return
	}

	user.IsEnabled = enable
	if enable {
		if user.PasswordHash == "" || user.PasswordHash == "PENDING_SETUP" {
			user.Status = model.UserStatusPendingSetup
		} else {
			user.Status = model.UserStatusActive
		}
	} else {
		user.Status = model.UserStatusDisabled
	}
	user.UpdatedAt = time.Now().UTC()
	if saveErr := uow.Users().Save(txCtx, user); saveErr != nil {
		appErr = apperror.NewAppError(saveErr, apperror.ErrCodeDBSave)
		return
	}

	// CRÍTICO: Llamar a TokenService.ForceLogout() si desactiva
	if !enable {
		log.Printf("INFO: User %s disabled. Revoking all tokens.", userID)
		if err := s.tokenService.RevokeAllUserTokens(ctx, userID); err != nil {
			log.Printf("ERROR: Failed to revoke tokens for disabled user %s: %v", userID, err)
			// Don't fail the transaction, but log the error. Security risk if revocation fails.
		}
	}

	// Publish UserStatusChanged event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"UserStatusChanged",
		user,
	); appErr != nil {
		return
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		appErr = apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
		return
	}

	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.UserStatusChanged).
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"is_enabled": enable}).
		Record()

	return nil
}

// UpdateUserABACReference updates the PrimaryOrgUnitReference for a user.
func (s *UserService) UpdateUserABACReference(ctx context.Context, userID uuid.UUID, reference string) (appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if user == nil {
		appErr = apperror.NewAppError(fmt.Errorf("user with id %s not found", userID), apperror.ErrCodeUserNotFound)
		return
	}

	user.PrimaryOrgUnitReference = reference
	user.UpdatedAt = time.Now().UTC()
	if saveErr := uow.Users().Save(txCtx, user); saveErr != nil {
		appErr = apperror.NewAppError(saveErr, apperror.ErrCodeDBSave)
		return
	}

	// Publica EntityLifecycleEvent
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"UserABACReferenceUpdated",
		user,
	); appErr != nil {
		return
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		appErr = apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
		return
	}

	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.UserAbacReferenceUpdated).
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"new_abac_reference": reference}).
		Record()

	return nil
}

// RequestPasswordReset initiates the password reset flow by generating a token.
func (s *UserService) RequestPasswordReset(ctx context.Context, email string) (appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	// 1. Find User by Email (Global Search)
	user, err := uow.Users().GetByEmail(txCtx, email, uuid.Nil) // Use uuid.Nil for global search
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodePasswordReset)
		return
	}
	// Per security best practices, do not reveal if user exists or not.
	// We return nil even if user is not found, but we log it internally.
	if user == nil {
		log.Printf("Password reset requested for non-existent email: %s", email)
		return nil
	}
	if !user.IsEnabled {
		log.Printf("Password reset requested for disabled user: %s", email)
		return nil
	}

	// 2. Generate Reset Token
	token, err := crypto.GenerateRandomString(32)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeInternal)
	}
	// Token valid for configured time
	expiry := time.Now().UTC().Add(s.resetTimeout)
	user.PasswordResetToken = token
	user.PasswordResetTokenExpiry = &expiry
	user.UpdatedAt = time.Now().UTC()

	if saveErr := uow.Users().Save(txCtx, user); saveErr != nil {
		return apperror.NewAppError(saveErr, apperror.ErrCodeDBSave)
	}

	// 3. Publish Event (e.g. to send email)
	// For now, we print to console in DEV mode as requested.
	if appErr := s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"PasswordResetRequestedEvent",
		map[string]interface{}{
			"user_id": user.ID,
			"email":   user.Email,
			"token":   token,
		},
	); appErr != nil {
		return appErr
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		return apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
	}

	// Audit Log
	// Context actor is likely anonymous.
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor("system", "SYSTEM").
		WithAction(model.UserPasswordResetRequested). // Use the defined constant
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"method": "link"}).
		Record()

	return nil
}

// CompletePasswordReset resets the password using the token.
func (s *UserService) CompletePasswordReset(ctx context.Context, email, token, newPassword string) (appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	// 1. Find User (Global Search)
	user, err := uow.Users().GetByEmail(txCtx, email, uuid.Nil) // Use uuid.Nil for global search
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodePasswordReset)
		return
	}
	if user == nil {
		appErr = apperror.NewAppError(fmt.Errorf("user with email %s not found", email), apperror.ErrCodeUserNotFound)
		return
	}
	if !user.IsEnabled {
		appErr = apperror.NewAppError(fmt.Errorf("user is disabled"), apperror.ErrCodeUserDeactivated)
		return
	}

	// 2. Validate Token
	if user.PasswordResetToken != token {
		appErr = apperror.NewAppError(fmt.Errorf("invalid token"), apperror.ErrCodeInvalidToken)
		return
	}
	if user.PasswordResetTokenExpiry == nil || user.PasswordResetTokenExpiry.Before(time.Now().UTC()) {
		appErr = apperror.NewAppError(fmt.Errorf("token expired"), apperror.ErrCodeTokenExpired)
		return
	}

	// 3. Hash New Password
	hashedPassword, hashErr := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if hashErr != nil {
		appErr = apperror.NewAppError(hashErr, apperror.ErrCodePasswordHash)
		return
	}
	user.PasswordHash = string(hashedPassword)

	// 4. Clear Token
	user.PasswordResetToken = ""
	user.PasswordResetTokenExpiry = nil
	user.Status = model.UserStatusActive
	user.UpdatedAt = time.Now().UTC()

	if saveErr := uow.Users().Save(txCtx, user); saveErr != nil {
		appErr = apperror.NewAppError(saveErr, apperror.ErrCodeDBSave)
		return
	}

	// 5. Publish UserPasswordChangedEvent
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"UserPasswordChangedEvent",
		user,
	); appErr != nil {
		return
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		appErr = apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
		return
	}

	// Audit Log
	actor := domain.GetActorFromContext(ctx)
	// If actor is not present (public endpoint), use system/anonymous
	actorID := actor.ID // Convert uuid.UUID to string
	actorType := actor.Type
	if actorID == "" || actorID == uuid.Nil.String() {
		actorID = "00000000-0000-0000-0000-000000000000" // System/Anonymous ID
		actorType = "SYSTEM"
	}

	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor(actorID, actorType).
		WithAction(model.UserPasswordChanged).
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"method": "reset_link"}).
		Record()

	return nil
}

// InitiateMFAEnrollment generates a new MFA secret, stores it temporarily, and returns provisioning details.
func (s *UserService) InitiateMFAEnrollment(ctx context.Context, userID uuid.UUID) (*dto.InitiateMFAEnrollmentResponse, *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if err != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if user == nil {
		return nil, apperror.NewAppError(fmt.Errorf("user with id %s not found", userID), apperror.ErrCodeUserNotFound)
	}

	// Check if user already has an active MFA factor of type TOTP (or other types)
	for _, factor := range user.MFAFactors {
		if factor.Type == "TOTP" && factor.IsVerified {
			return nil, apperror.NewAppError(fmt.Errorf("user %s already has a verified TOTP MFA factor", userID), apperror.ErrCodeMFAAlreadyEnrolled)
		}
	}

	// Generate TOTP secret
	otpKey, err := mfa.GenerateTOTPSecret(user.Email)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeMFAGenerationFailed)
	}

	// Generate QR Code
	qrCodeImage, err := mfa.GenerateQRCode(otpKey.URL())
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeMFAGenerationFailed)
	}

	// Store temporary secret and expiry in user model
	tempSecretExpiry := time.Now().UTC().Add(5 * time.Minute) // Secret valid for 5 minutes
	user.MFATempSecret = otpKey.Secret()
	user.MFATempSecretExpiry = &tempSecretExpiry
	user.UpdatedAt = time.Now().UTC()

	if saveErr := uow.Users().Save(txCtx, user); saveErr != nil {
		return nil, apperror.NewAppError(saveErr, apperror.ErrCodeDBSave)
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		return nil, apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
	}

	response := &dto.InitiateMFAEnrollmentResponse{
		Type:               "TOTP",
		SecretKey:          otpKey.Secret(),
		QRCodeImageURL:     qrCodeImage,
		OTPProvisioningURI: otpKey.URL(),
	}

	return response, nil
}

// CompleteMFAEnrollment verifies the TOTP code and permanently enrolls the MFA factor.
func (s *UserService) CompleteMFAEnrollment(ctx context.Context, userID uuid.UUID, req *dto.CompleteMFAEnrollmentRequest) *apperror.AppError {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if err != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if user == nil {
		return apperror.NewAppError(fmt.Errorf("user with id %s not found", userID), apperror.ErrCodeUserNotFound)
	}

	// Check for existing verified MFA factor of this type
	for _, factor := range user.MFAFactors {
		if factor.Type == req.Type && factor.IsVerified {
			return apperror.NewAppError(fmt.Errorf("user %s already has a verified %s MFA factor", userID, req.Type), apperror.ErrCodeMFAAlreadyEnrolled)
		}
	}

	// Retrieve temporary secret
	if user.MFATempSecret == "" || user.MFATempSecretExpiry == nil || user.MFATempSecretExpiry.Before(time.Now().UTC()) {
		return apperror.NewAppError(fmt.Errorf("no pending MFA enrollment or temporary secret expired for user %s", userID), apperror.ErrCodeMFAPendingEnrollmentExpired)
	}

	// Validate TOTP code
	if !mfa.ValidateTOTP(user.MFATempSecret, req.VerificationCode) {
		return apperror.NewAppError(fmt.Errorf("invalid verification code for user %s", userID), apperror.ErrCodeInvalidMFAVerificationCode)
	}

	// Encrypt the secret before storing
	encryptedSecret, cryptErr := s.cryptoUtil.Encrypt(user.MFATempSecret)
	if cryptErr != nil {
		return apperror.NewAppError(fmt.Errorf("failed to encrypt MFA secret for user %s: %w", userID, cryptErr), apperror.ErrCodeInternal)
	}

	// Enroll MFA Factor
	newMFAFactor := model.MFAFactor{
		Type:               req.Type,
		SecretKeyEncrypted: encryptedSecret, // Store the encrypted secret
		IsVerified:         true,
	}

	// Replace existing unverified factor or append new one
	found := false
	for i, factor := range user.MFAFactors {
		if factor.Type == req.Type {
			user.MFAFactors[i] = newMFAFactor
			found = true
			break
		}
		// If there's an existing unverified factor of the same type, we should replace it.
		// If there's no existing factor, we append.
	}
	if !found {
		user.MFAFactors = append(user.MFAFactors, newMFAFactor)
	}

	// Clear temporary secret
	user.MFATempSecret = ""
	user.MFATempSecretExpiry = nil
	user.UpdatedAt = time.Now().UTC()

	if saveErr := uow.Users().Save(txCtx, user); saveErr != nil {
		return apperror.NewAppError(saveErr, apperror.ErrCodeDBSave)
	}

	// Publish UserMFAEnrolled event
	if publishErr := s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"UserMFAEnrolled",
		user,
	); publishErr != nil {
		return publishErr
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		return apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
	}

	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.UserMfaEnrolled).
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"mfa_factor_type": req.Type}).
		Record()

	return nil
}

// DeregisterMFA deregisters an MFA factor for a user.
func (s *UserService) DeregisterMFA(ctx context.Context, userID uuid.UUID, mfaFactorType string) (appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeMFA)
		return
	}
	if user == nil {
		appErr = apperror.NewAppError(fmt.Errorf("user with id %s not found", userID), apperror.ErrCodeUserNotFound)
		return
	}

	// Mutar el array MFAFactors (placeholder)
	var updatedMFAFactors []model.MFAFactor
	for _, factor := range user.MFAFactors {
		if factor.Type != mfaFactorType {
			updatedMFAFactors = append(updatedMFAFactors, factor)
		}
	}
	user.MFAFactors = updatedMFAFactors
	log.Printf("INFO: MFA factor %s deregistered for user %s.", mfaFactorType, userID)
	user.UpdatedAt = time.Now().UTC()

	if saveErr := uow.Users().Save(txCtx, user); saveErr != nil {
		appErr = apperror.NewAppError(saveErr, apperror.ErrCodeDBSave)
		return
	}

	// Publish UserMFADeregistered event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"UserMFADeregistered",
		user,
	); appErr != nil {
		return
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		appErr = apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
		return
	}

	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.UserMfaDeregistered).
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"mfa_factor_type": mfaFactorType}).
		Record()

	return nil
}

// UpdateUserProfile updates a user's profile information, including email.
func (s *UserService) UpdateUserProfile(ctx context.Context, userID uuid.UUID, updateReq dto.UpdateUserRequest) (appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if user == nil {
		appErr = apperror.NewAppError(fmt.Errorf("user with id %s not found", userID), apperror.ErrCodeUserNotFound)
		return
	}

	actor := domain.GetActorFromContext(ctx)
	sourceIp := domain.GetSourceIPFromContext(ctx)

	emailChanged := false
	personalInfoChanged := false
	statusChanged := false
	details := make(map[string]interface{})

	if updateReq.Status != "" && user.Status != updateReq.Status {
		// Basic validation: must be one of the allowed statuses
		if updateReq.Status != model.UserStatusActive &&
			updateReq.Status != model.UserStatusPendingSetup &&
			updateReq.Status != model.UserStatusDisabled {
			appErr = apperror.NewAppError(fmt.Errorf("invalid status: %s", updateReq.Status), apperror.ErrCodeValidation)
			return
		}
		details["old_status"] = user.Status
		user.Status = updateReq.Status
		details["new_status"] = user.Status
		statusChanged = true
	}

	if updateReq.Email != nil && user.Email != *updateReq.Email {
		// Check if new email already exists
		existingUserWithEmail, err := uow.Users().GetByEmail(txCtx, *updateReq.Email, uuid.Nil) // Check globally or within tenant? Assuming globally for uniqueness.
		if err != nil {
			appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
			return
		}
		if existingUserWithEmail != nil && existingUserWithEmail.ID != user.ID {
			appErr = apperror.NewAppError(fmt.Errorf("user with email %s already exists", *updateReq.Email), apperror.ErrCodeUserExists)
			return
		}

		details["old_email"] = user.Email
		user.Email = *updateReq.Email
		user.IsEmailVerified = false // Email needs re-verification
		details["new_email"] = user.Email
		emailChanged = true
	}

	if updateReq.FirstName != nil && user.FirstName != *updateReq.FirstName {
		details["old_first_name"] = user.FirstName
		user.FirstName = *updateReq.FirstName
		details["new_first_name"] = user.FirstName
		personalInfoChanged = true
	}
	if updateReq.LastName != nil && user.LastName != *updateReq.LastName {
		details["old_last_name"] = user.LastName
		user.LastName = *updateReq.LastName
		details["new_last_name"] = user.LastName
		personalInfoChanged = true
	}
	// Add other personal info fields as needed

	if !emailChanged && !personalInfoChanged && !statusChanged {
		appErr = apperror.NewAppError(fmt.Errorf("no user information to update"), apperror.ErrCodeNoChanges)
		return
	}

	user.UpdatedAt = time.Now().UTC()

	if saveErr := uow.Users().Save(txCtx, user); saveErr != nil {
		appErr = apperror.NewAppError(saveErr, apperror.ErrCodeDBSave)
		return
	}

	// Publish UserUpdated event for Typesense sync (within transaction)
	if pubErr := s.eventPublisher.Publish(txCtx, uow, user.ID, "User", "UserUpdated", user); pubErr != nil {
		appErr = pubErr
		return
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		appErr = apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
		return
	}

	if emailChanged {
		s.auditor.NewLogEntry(ctx).
			WithTenant(user.TenantID.String()).
			WithActor(actor.ID, actor.Type).
			WithAction(model.UserEmailChanged).
			WithTarget(user.ID.String(), "User").
			WithSourceIP(sourceIp).
			WithDetails(map[string]interface{}{"old_email": details["old_email"], "new_email": details["new_email"]}).
			Record()
	}

	if personalInfoChanged {
		// Filter details to only include personal info changes for this log
		personalDetails := make(map[string]interface{})
		if old, ok := details["old_first_name"]; ok {
			personalDetails["old_first_name"] = old
		}
		if new, ok := details["new_first_name"]; ok {
			personalDetails["new_first_name"] = new
		}
		if old, ok := details["old_last_name"]; ok {
			personalDetails["old_last_name"] = old
		}
		if new, ok := details["new_last_name"]; ok {
			personalDetails["new_last_name"] = new
		}

		s.auditor.NewLogEntry(ctx).
			WithTenant(user.TenantID.String()).
			WithActor(actor.ID, actor.Type).
			WithAction(model.UserPersonalInfoUpdated).
			WithTarget(user.ID.String(), "User").
			WithSourceIP(sourceIp).
			WithDetails(personalDetails).
			Record()
	}

	return nil
}

// AddRoleToUser assigns a role to a user.
func (s *UserService) AddRoleToUser(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	// 1. Get User
	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if user == nil {
		appErr = apperror.NewAppError(fmt.Errorf("user with id %s not found", userID), apperror.ErrCodeUserNotFound)
		return
	}

	// 2. Get Role
	role, err := uow.Roles().GetByID(txCtx, roleID)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if role == nil {
		appErr = apperror.NewAppError(fmt.Errorf("role with id %s not found", roleID), apperror.ErrCodeRoleNotFound)
		return
	}

	// 3. Business Rule: Tenant Match
	if user.TenantID != role.TenantID {
		appErr = apperror.NewAppError(fmt.Errorf("user and role must belong to the same tenant"), apperror.ErrCodeTenantMismatch)
		return
	}

	// 4. Business Rule: Check if role already assigned
	for _, existingRoleID := range user.RoleIDs {
		if existingRoleID == roleID {
			appErr = apperror.NewAppError(fmt.Errorf("role %s is already assigned to user %s", roleID, userID), apperror.ErrCodeUserRoleAlreadyExists)
			return
		}
	}

	// 5. Business Rule: Domain Check for role limit
	if err := user.CanAssignRole(); err != nil {
		return err
	}

	// 6. Assign Role
	user.RoleIDs = append(user.RoleIDs, roleID)
	user.UpdatedAt = time.Now().UTC()

	if err := uow.Users().Save(txCtx, user); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return
	}

	// 7. Publish Event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"UserRoleAdded",
		map[string]interface{}{"user_id": user.ID, "role_id": roleID},
	); appErr != nil {
		return
	}

	// 8. Commit
	if err := uow.Commit(txCtx); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
		return
	}

	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.RoleAssignedToUser).
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"assigned_role_id": roleID.String()}).
		Record()

	return nil
}

// RemoveRoleFromUser removes a role from a user.
func (s *UserService) RemoveRoleFromUser(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	// 1. Get User
	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if user == nil {
		appErr = apperror.NewAppError(fmt.Errorf("user with id %s not found", userID), apperror.ErrCodeUserNotFound)
		return
	}

	// 2. Find and remove role
	found := false
	roleIndex := -1
	for i, existingRoleID := range user.RoleIDs {
		if existingRoleID == roleID {
			found = true
			roleIndex = i
			break
		}
	}

	if !found {
		appErr = apperror.NewAppError(fmt.Errorf("role %s is not assigned to user %s", roleID, userID), apperror.ErrCodeUserRoleNotAssigned)
		return
	}

	// 3. Remove role from slice
	user.RoleIDs = append(user.RoleIDs[:roleIndex], user.RoleIDs[roleIndex+1:]...)
	user.UpdatedAt = time.Now().UTC()

	if err := uow.Users().Save(txCtx, user); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return
	}

	// 4. Invalidate Permissions Cache
	if err := s.permissionCache.InvalidatePermissions(ctx, user.ID); err != nil {
		log.Printf("Warning: Failed to invalidate permissions cache for user %s: %v", user.ID, err)
	}

	// 5. Publish Event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"UserRoleRemoved",
		map[string]interface{}{"user_id": user.ID, "role_id": roleID},
	); appErr != nil {
		return
	}

	// 6. Commit
	if err := uow.Commit(txCtx); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
		return
	}

	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.RoleRemovedFromUser).
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"removed_role_id": roleID.String()}).
		Record()

	return nil
}

// AddUserToGroup adds a user to a specific group.
func (s *UserService) AddUserToGroup(ctx context.Context, userID, groupID uuid.UUID) (appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	// 1. Get User
	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if user == nil {
		appErr = apperror.NewAppError(fmt.Errorf("user with id %s not found", userID), apperror.ErrCodeUserNotFound)
		return
	}

	// 2. Get Group
	group, err := uow.Groups().FindByID(txCtx, user.TenantID, groupID) // Assuming groups repository is accessible via UoW
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if group == nil {
		appErr = apperror.NewAppError(fmt.Errorf("group with id %s not found for tenant %s", groupID, user.TenantID), apperror.ErrCodeGroupNotFound)
		return
	}

	// 3. Business Rule: Tenant Match
	if user.TenantID != group.TenantID {
		appErr = apperror.NewAppError(fmt.Errorf("user and group must belong to the same tenant"), apperror.ErrCodeTenantMismatch)
		return
	}

	// 4. Business Rule: Check if user is already in group
	for _, existingGroupID := range user.GroupIDs {
		if existingGroupID == groupID {
			appErr = apperror.NewAppError(fmt.Errorf("user %s is already a member of group %s", userID, groupID), apperror.ErrCodeUserGroupAlreadyExists)
			return
		}
	}

	// 5. Add user to group
	user.GroupIDs = append(user.GroupIDs, groupID)
	user.UpdatedAt = time.Now().UTC()

	if err := uow.Users().Save(txCtx, user); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return
	}

	// 6. Publish Event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"UserAddedToGroupEvent",
		map[string]interface{}{"user_id": user.ID, "group_id": groupID},
	); appErr != nil {
		return
	}

	// 7. Commit
	if err := uow.Commit(txCtx); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
		return
	}

	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.GroupAssignedToUser).
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"assigned_group_id": groupID.String()}).
		Record()

	return nil
}

// RemoveUserFromGroup removes a user from a specific group.
func (s *UserService) RemoveUserFromGroup(ctx context.Context, userID, groupID uuid.UUID) (appErr *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		} else if appErr != nil {
			_ = uow.Rollback(txCtx)
		}
	}()

	// 1. Get User
	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDB)
		return
	}
	if user == nil {
		appErr = apperror.NewAppError(fmt.Errorf("user with id %s not found", userID), apperror.ErrCodeUserNotFound)
		return
	}

	// 2. Find and remove group ID
	found := false
	groupIndex := -1
	for i, existingGroupID := range user.GroupIDs {
		if existingGroupID == groupID {
			found = true
			groupIndex = i
			break
		}
	}

	if !found {
		appErr = apperror.NewAppError(fmt.Errorf("user %s is not a member of group %s", userID, groupID), apperror.ErrCodeUserGroupNotAssigned)
		return
	}

	// 3. Remove group from slice
	user.GroupIDs = append(user.GroupIDs[:groupIndex], user.GroupIDs[groupIndex+1:]...)
	user.UpdatedAt = time.Now().UTC()

	if err := uow.Users().Save(txCtx, user); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeDBSave)
		return
	}

	// 4. Publish Event
	if appErr = s.eventPublisher.Publish(
		txCtx,
		uow,
		user.ID,
		"User",
		"UserRemovedFromGroupEvent",
		map[string]interface{}{"user_id": user.ID, "group_id": groupID},
	); appErr != nil {
		return
	}

	// 5. Commit
	if err := uow.Commit(txCtx); err != nil {
		appErr = apperror.NewAppError(err, apperror.ErrCodeUOWCommit)
		return
	}

	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.GroupRemovedFromUser).
		WithTarget(user.ID.String(), "User").
		WithDetails(map[string]interface{}{"removed_group_id": groupID.String()}).
		Record()

	return nil
}

// GetUserPermissions retrieves the permissions for a user, using a cache for performance.
func (s *UserService) GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]string, *apperror.AppError) {
	// 1. Try Cache
	cached, err := s.permissionCache.GetPermissions(ctx, userID)
	if err != nil {
		log.Printf("Error getting permissions from cache: %v", err)
		// continue to DB
	} else if cached != nil {
		return cached, nil
	}

	// 2. DB Fallback
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		_ = uow.Rollback(txCtx)
	}()

	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if user == nil {
		return nil, apperror.NewAppError(fmt.Errorf("user not found"), apperror.ErrCodeUserNotFound)
	}

	// 2.5 Super Admin Bypass
	if user.IsSuperAdmin {
		allPerms := []string{"*"}
		if err := s.permissionCache.SetPermissions(ctx, userID, allPerms, 15*time.Minute); err != nil {
			log.Printf("Error setting permissions cache: %v", err)
		}
		return allPerms, nil
	}

	// 3. Get Roles
	if len(user.RoleIDs) == 0 {
		// No roles, no permissions. Cache empty list.
		if err := s.permissionCache.SetPermissions(ctx, userID, []string{}, 15*time.Minute); err != nil {
			log.Printf("Error setting permissions cache: %v", err)
		}
		return []string{}, nil
	}

	roles, err := uow.Roles().GetByIDs(txCtx, user.RoleIDs)
	if err != nil {
		return nil, apperror.NewAppError(err, apperror.ErrCodeDB)
	}

	// 4. Flatten permissions
	permMap := make(map[string]struct{})
	for _, role := range roles {
		for _, p := range role.Permissions {
			permMap[p] = struct{}{}
		}
	}

	permissions := make([]string, 0, len(permMap))
	for p := range permMap {
		permissions = append(permissions, p)
	}

	// 5. Cache
	if err := s.permissionCache.SetPermissions(ctx, userID, permissions, 15*time.Minute); err != nil {
		log.Printf("Error setting permissions cache: %v", err)
	}

	return permissions, nil
}

// SetupPassword verifies the magic link token and sets the user's password.

// VerifyMFA validates the MFA code for a user during login (after password verification).
func (s *UserService) VerifyMFA(ctx context.Context, userID uuid.UUID, otp string) (bool, *apperror.AppError) {
	uow, err := s.uowFactory.New(ctx)
	if err != nil {
		return false, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	txCtx, err := uow.Start(ctx)
	if err != nil {
		return false, apperror.NewAppError(err, apperror.ErrCodeUOWStart)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = uow.Rollback(txCtx)
			panic(r)
		}
		// We commit inside if successful, otherwise rollback is handled or auto-discarded
		_ = uow.Rollback(txCtx)
	}()

	user, err := uow.Users().GetByID(txCtx, userID)
	if err != nil {
		return false, apperror.NewAppError(err, apperror.ErrCodeDB)
	}
	if user == nil {
		return false, apperror.NewAppError(fmt.Errorf("user not found"), apperror.ErrCodeUserNotFound)
	}

	mfaVerified := false
	for _, factor := range user.MFAFactors {
		if factor.Type == "TOTP" && factor.IsVerified {
			decryptedSecret, decryptErr := s.cryptoUtil.Decrypt(factor.SecretKeyEncrypted)
			if decryptErr != nil {
				return false, apperror.NewAppError(fmt.Errorf("failed to decrypt mfa secret: %w", decryptErr), apperror.ErrCodeInternal)
			}
			if mfa.ValidateTOTP(decryptedSecret, otp) {
				mfaVerified = true
				break
			}
		}
	}

	if !mfaVerified {
		// Log failed attempt
		actor := domain.GetActorFromContext(ctx)
		s.auditor.NewLogEntry(ctx).
			WithTenant(user.TenantID.String()).
			WithActor(actor.ID, actor.Type).
			WithAction(model.UserMfaChallenge).
			WithTarget(user.ID.String(), "User").
			WithSourceIP(domain.GetSourceIPFromContext(ctx)).
			WithDetails(map[string]interface{}{"success": false}).
			Record()
		return false, nil // Return false (invalid), not error (system error)
	}

	// MFA Success
	user.LastLoginAt = time.Now()
	// No need to update LastLogin here if we do it in final step?
	// But VerifyMFA is the final step of login in this flow.
	if updateErr := uow.Users().UpdateLastLogin(txCtx, user.ID); updateErr != nil {
		log.Printf("Warning: Failed to update last login for user %s: %v", user.ID, updateErr)
	}

	if commitErr := uow.Commit(txCtx); commitErr != nil {
		return false, apperror.NewAppError(commitErr, apperror.ErrCodeUOWCommit)
	}

	// Audit Success
	actor := domain.GetActorFromContext(ctx)
	s.auditor.NewLogEntry(ctx).
		WithTenant(user.TenantID.String()).
		WithActor(actor.ID, actor.Type).
		WithAction(model.UserMfaChallenge).
		WithTarget(user.ID.String(), "User").
		WithSourceIP(domain.GetSourceIPFromContext(ctx)).
		WithDetails(map[string]interface{}{"success": true}).
		Record()

	return true, nil
}
