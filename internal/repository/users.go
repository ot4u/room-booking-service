package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/avito-internships/test-backend-1-ot4u/internal/database/sqlc"
	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

func (r *Repository) CreateUser(ctx context.Context, u domain.User, passwordHash *string) (domain.User, error) {
	var ph pgtype.Text
	if passwordHash != nil {
		ph = pgtype.Text{String: *passwordHash, Valid: true}
	}
	row, err := r.q.CreateUser(ctx, sqlc.CreateUserParams{
		ID:           u.ID,
		Email:        u.Email,
		PasswordHash: ph,
		Role:         string(u.Role),
	})
	if err != nil {
		return domain.User{}, err
	}
	return userFromRow(row), nil
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, err
	}
	return userFromRow(row), nil
}

func (r *Repository) GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return domain.User{}, err
	}
	return userFromRow(row), nil
}
