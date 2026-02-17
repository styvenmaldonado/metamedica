package mem

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-go/internal/domain/model"
	"github.com/metamedica/metamedica-auth-go/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// userRepository is an in-memory implementation of UserRepository for testing.
type userRepository struct {
	users map[uuid.UUID]*model.User
	mu    sync.RWMutex
}

// NewUserRepository creates a new in-memory user repository with a default user.
func NewUserRepository() repository.UserRepository {
	users := make(map[uuid.UUID]*model.User)

	// Create a default user for testing
	userID, _ := uuid.Parse("097b3494-eeb7-4c42-b50d-51d9552dd125")
	tenantID, _ := uuid.Parse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	password := "password"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	defaultUser := &model.User{
		ID:           userID,
		TenantID:     tenantID,
		Email:        "test@example.com",
		PasswordHash: string(hashedPassword),
		IsEnabled:    true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	users[userID] = defaultUser

	return &userRepository{
		users: users,
	}
}

func (r *userRepository) Save(ctx context.Context, user *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	r.users[user.ID] = user
	return nil
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	user, ok := r.users[id]
	if !ok {
		return nil, nil // Not found
	}
	return user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, user := range r.users {
		if user.Email == email {
			// In-memory repo doesn't check tenantID for simplicity
			return user, nil
		}
	}
	return nil, nil // Not found
}

func (r *userRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	user, ok := r.users[userID]
	if ok {
		user.LastLoginAt = time.Now()
		r.users[userID] = user
	}
	return nil
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.users, id)
	return nil
}

func (r *userRepository) CountByRoleID(ctx context.Context, roleID uuid.UUID) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	count := 0
	for _, user := range r.users {
		for _, rid := range user.RoleIDs {
			if rid == roleID {
				count++
				break
			}
		}
	}
	return count, nil
}

func (r *userRepository) AddUserToGroup(ctx context.Context, userID, groupID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, ok := r.users[userID]
	if !ok {
		return fmt.Errorf("user %s not found", userID)
	}

	for _, id := range user.GroupIDs {
		if id == groupID {
			return fmt.Errorf("user %s is already in group %s", userID, groupID)
		}
	}

	user.GroupIDs = append(user.GroupIDs, groupID)
	user.UpdatedAt = time.Now()
	r.users[userID] = user
	return nil
}

func (r *userRepository) RemoveUserFromGroup(ctx context.Context, userID, groupID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, ok := r.users[userID]
	if !ok {
		return fmt.Errorf("user %s not found", userID)
	}

	found := false
	for i, id := range user.GroupIDs {
		if id == groupID {
			user.GroupIDs = append(user.GroupIDs[:i], user.GroupIDs[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("user %s is not in group %s", userID, groupID)
	}

	user.UpdatedAt = time.Now()
	r.users[userID] = user
	return nil
}
