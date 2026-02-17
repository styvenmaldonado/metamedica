package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
)

// UserServiceInterface defines the contract for user-related application services.
type UserServiceInterface interface {
	GetUserByID(ctx context.Context, userID uuid.UUID) (*model.User, *apperror.AppError)
	CreateUser(ctx context.Context, user *model.User) (*model.User, *apperror.AppError)
	SetupPassword(ctx context.Context, email, token, newPassword string) *apperror.AppError
	Authenticate(ctx context.Context, email, password string, otp *string) (*model.User, *apperror.AppError)
	ChangeUserStatus(ctx context.Context, userID uuid.UUID, enable bool) *apperror.AppError
	UpdateUserABACReference(ctx context.Context, userID uuid.UUID, reference string) *apperror.AppError
	RequestPasswordReset(ctx context.Context, email string) *apperror.AppError
	CompletePasswordReset(ctx context.Context, email, token, newPassword string) *apperror.AppError
	InitiateMFAEnrollment(ctx context.Context, userID uuid.UUID) (*dto.InitiateMFAEnrollmentResponse, *apperror.AppError)
	CompleteMFAEnrollment(ctx context.Context, userID uuid.UUID, req *dto.CompleteMFAEnrollmentRequest) *apperror.AppError
	DeregisterMFA(ctx context.Context, userID uuid.UUID, mfaFactorType string) *apperror.AppError
	AddRoleToUser(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) *apperror.AppError
	RemoveRoleFromUser(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) *apperror.AppError
	AddUserToGroup(ctx context.Context, userID, groupID uuid.UUID) *apperror.AppError
	RemoveUserFromGroup(ctx context.Context, userID, groupID uuid.UUID) *apperror.AppError
	UpdateUserProfile(ctx context.Context, userID uuid.UUID, updateReq dto.UpdateUserRequest) (appErr *apperror.AppError)
	GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]string, *apperror.AppError)
	VerifyMFA(ctx context.Context, userID uuid.UUID, otp string) (bool, *apperror.AppError)
}
