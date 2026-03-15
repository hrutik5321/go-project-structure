package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"folderstructure-go/internal/models"
	"folderstructure-go/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("resource not found")
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id string) (*models.User, error)
}

type UserUsecase interface {
	Create(ctx context.Context, input CreateUserInput) (*models.User, error)
	GetByID(ctx context.Context, id string) (*models.User, error)
}

type userUsecase struct {
	repo    UserRepository
	timeout time.Duration
}

type CreateUserInput struct {
	Name  string
	Email string
}

func NewUserUsecase(repo UserRepository, timeout time.Duration) UserUsecase {
	return &userUsecase{repo: repo, timeout: timeout}
}

func (u *userUsecase) Create(ctx context.Context, input CreateUserInput) (*models.User, error) {
	name := strings.TrimSpace(input.Name)
	email := strings.TrimSpace(input.Email)
	if name == "" || email == "" {
		return nil, ErrInvalidInput
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	now := time.Now().UTC()
	user := &models.User{
		ID:        uuid.NewString(),
		Name:      name,
		Email:     strings.ToLower(email),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := u.repo.Create(ctxTimeout, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (u *userUsecase) GetByID(ctx context.Context, id string) (*models.User, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrInvalidInput
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	user, err := u.repo.GetByID(ctxTimeout, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return user, nil
}
