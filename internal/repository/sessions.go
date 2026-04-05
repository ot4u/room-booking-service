package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/avito-internships/test-backend-1-ot4u/internal/database/sqlc"
)

func (r *Repository) CreateSession(ctx context.Context, userID uuid.UUID, token string, expiresAt time.Time) error {
	return r.q.CreateSession(ctx, sqlc.CreateSessionParams{
		UserID:    userID,
		Token:     token,
		ExpiresAt: pgtype.Timestamp{Time: expiresAt.UTC(), Valid: true},
	})
}

func (r *Repository) HasSession(ctx context.Context, userID uuid.UUID, token string) (bool, error) {
	return r.q.HasSession(ctx, sqlc.HasSessionParams{
		UserID: userID,
		Token:  token,
	})
}
