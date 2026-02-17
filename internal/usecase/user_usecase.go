package usecase

import (
	"context"
	"time"

	"go-enterprise-template/internal/domain"
	"go-enterprise-template/pkg/errors"

	"github.com/google/uuid"
)

type UserUsecase struct {
	userRepo domain.UserRepository
	// eventBus, etc.
}

func NewUserUsecase(userRepo domain.UserRepository) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
	}
}

func (uc *UserUsecase) Register(ctx context.Context, name, email, password, role string) (*domain.User, error) {
	// 1. Validate Input
	if name == "" || email == "" || password == "" {
		return nil, errors.BadRequest("All fields are required")
	}

	// 2. Check if user exists (Optional, repo might handle duplicate error, but good to check)
	existingUser, _ := uc.userRepo.GetByEmail(ctx, email)
	if existingUser != nil {
		return nil, errors.Conflict("Email already registered")
	}

	// 3. Hash Password (Placeholder, use bcrypt in real app)
	hashedPassword := password + "_hashed"

	// 4. Create User Entity
	user := &domain.User{
		ID:        uuid.New().String(),
		Name:      name,
		Email:     email,
		Password:  hashedPassword,
		Role:      role,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 5. Save to Repo
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (uc *UserUsecase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return uc.userRepo.GetByID(ctx, id)
}
