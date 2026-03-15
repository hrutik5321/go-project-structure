package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"folderstructure-go/internal/database/postgres/sqlc"
	"folderstructure-go/internal/models"
)

type postgresUserRepository struct {
	queries *sqlc.Queries
}

func NewPostgresUserRepository(db *sql.DB) UserRepository {
	return &postgresUserRepository{queries: sqlc.New(db)}
}

func (r *postgresUserRepository) Create(ctx context.Context, user *models.User) error {
	err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert user postgres: %w", err)
	}
	return nil
}

func (r *postgresUserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	userRow, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("query user postgres: %w", err)
	}

	return &models.User{
		ID:        userRow.ID,
		Name:      userRow.Name,
		Email:     userRow.Email,
		CreatedAt: userRow.CreatedAt,
		UpdatedAt: userRow.UpdatedAt,
	}, nil
}
