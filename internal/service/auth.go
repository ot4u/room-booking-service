package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"github.com/avito-internships/test-backend-1-ot4u/internal/auth"
	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

// DummyUserIDForRole возвращает фиксированный UUID тестового пользователя для роли (для /dummyLogin и тестов).
func DummyUserIDForRole(role domain.Role) (uuid.UUID, error) {
	switch role {
	case domain.RoleAdmin:
		return auth.DummyAdminUserID, nil
	case domain.RoleUser:
		return auth.DummyRegularUserID, nil
	default:
		return uuid.Nil, ErrInvalidInput
	}
}

// DummyLogin выдаёт JWT с user_id и role для стабильных тестовых UUID (admin/user).
func (s *Service) DummyLogin(ctx context.Context, role domain.Role) (string, error) {
	uid, err := DummyUserIDForRole(role)
	if err != nil {
		return "", err
	}
	token, err := s.jwt.Sign(uid, role)
	if err != nil {
		return "", err
	}
	if err := s.sessions.CreateSession(ctx, uid, token, time.Now().UTC().Add(s.cfg.JWTTTL)); err != nil {
		return "", err
	}
	return token, nil
}

// Register создаёт пользователя с bcrypt-хешем пароля (дополнительный эндпоинт).
func (s *Service) Register(ctx context.Context, email, password string, role domain.Role) (domain.User, error) {
	if email == "" || password == "" {
		return domain.User{}, ErrInvalidInput
	}
	if role != domain.RoleAdmin && role != domain.RoleUser {
		return domain.User{}, ErrInvalidInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}
	h := string(hash)
	u := domain.User{
		ID:    uuid.New(),
		Email: email,
		Role:  role,
	}
	out, err := s.users.CreateUser(ctx, u, &h)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, ErrEmailAlreadyExists
		}
		return domain.User{}, err
	}
	out.PasswordHash = nil
	return out, nil
}

// Login проверяет email/пароль и возвращает JWT.
func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}
	if u.PasswordHash == nil {
		return "", ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*u.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}
	token, err := s.jwt.Sign(u.ID, u.Role)
	if err != nil {
		return "", err
	}
	if err := s.sessions.CreateSession(ctx, u.ID, token, time.Now().UTC().Add(s.cfg.JWTTTL)); err != nil {
		return "", err
	}
	return token, nil
}
