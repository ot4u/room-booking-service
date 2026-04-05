package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/avito-internships/test-backend-1-ot4u/internal/auth"
	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
	"github.com/avito-internships/test-backend-1-ot4u/internal/service"
	conferencemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/conference"
	servicemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/service"
)

func TestDummyUserIDForRole(t *testing.T) {
	tests := []struct {
		name    string
		role    domain.Role
		wantID  uuid.UUID
		wantErr error
	}{
		{name: "admin", role: domain.RoleAdmin, wantID: auth.DummyAdminUserID},
		{name: "user", role: domain.RoleUser, wantID: auth.DummyRegularUserID},
		{name: "invalid role", role: domain.Role("guest"), wantID: uuid.Nil, wantErr: service.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotID, err := service.DummyUserIDForRole(tt.role)
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantID, gotID)
		})
	}
}

func TestDummyLogin(t *testing.T) {
	tests := []struct {
		name      string
		role      domain.Role
		setup     func(*servicemocks.TokenIssuer, *servicemocks.SessionRepository)
		wantToken string
		wantErr   error
		anyErr    bool
	}{
		{
			name: "success user",
			role: domain.RoleUser,
			setup: func(jwt *servicemocks.TokenIssuer, sessions *servicemocks.SessionRepository) {
				jwt.On("Sign", auth.DummyRegularUserID, domain.RoleUser).Return("dummy-token", nil).Once()
				sessions.On("CreateSession", mock.Anything, auth.DummyRegularUserID, "dummy-token", mock.AnythingOfType("time.Time")).Return(nil).Once()
			},
			wantToken: "dummy-token",
		},
		{
			name:    "invalid role",
			role:    domain.Role("guest"),
			wantErr: service.ErrInvalidInput,
		},
		{
			name: "signer error",
			role: domain.RoleAdmin,
			setup: func(jwt *servicemocks.TokenIssuer, sessions *servicemocks.SessionRepository) {
				jwt.On("Sign", auth.DummyAdminUserID, domain.RoleAdmin).Return("", errors.New("sign failed")).Once()
			},
			anyErr: true,
		},
		{
			name: "session error",
			role: domain.RoleAdmin,
			setup: func(jwt *servicemocks.TokenIssuer, sessions *servicemocks.SessionRepository) {
				jwt.On("Sign", auth.DummyAdminUserID, domain.RoleAdmin).Return("admin-token", nil).Once()
				sessions.On("CreateSession", mock.Anything, auth.DummyAdminUserID, "admin-token", mock.AnythingOfType("time.Time")).Return(errors.New("session failed")).Once()
			},
			anyErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := servicemocks.NewUserRepository(t)
			rooms := servicemocks.NewRoomRepository(t)
			schedules := servicemocks.NewScheduleRepository(t)
			slots := servicemocks.NewSlotRepository(t)
			bookings := servicemocks.NewBookingRepository(t)
			sessions := servicemocks.NewSessionRepository(t)
			tx := servicemocks.NewTxManager(t)
			jwt := servicemocks.NewTokenIssuer(t)
			conf := conferencemocks.NewProvider(t)
			svc := newServiceForUnit(users, rooms, schedules, slots, bookings, sessions, tx, jwt, conf)

			if tt.setup != nil {
				tt.setup(jwt, sessions)
			}

			token, err := svc.DummyLogin(context.Background(), tt.role)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else if tt.anyErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.wantErr != nil || tt.anyErr {
				require.Empty(t, token)
				return
			}
			require.Equal(t, tt.wantToken, token)
		})
	}
}

func TestRegister(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		pass    string
		role    domain.Role
		setup   func(*servicemocks.UserRepository)
		wantErr error
		assert  func(*testing.T, domain.User)
	}{
		{
			name:  "success",
			email: "user@example.com",
			pass:  "secret",
			role:  domain.RoleUser,
			setup: func(users *servicemocks.UserRepository) {
				users.On("CreateUser", mock.Anything, mock.MatchedBy(func(u domain.User) bool {
					return u.Email == "user@example.com" && u.Role == domain.RoleUser && u.ID != uuid.Nil
				}), mock.MatchedBy(func(hash *string) bool {
					return hash != nil && *hash != ""
				})).Return(func(_ context.Context, u domain.User, _ *string) domain.User {
					u.PasswordHash = nil
					return u
				}, nil).Once()
			},
			assert: func(t *testing.T, got domain.User) {
				require.Equal(t, "user@example.com", got.Email)
				require.Equal(t, domain.RoleUser, got.Role)
				require.Nil(t, got.PasswordHash)
			},
		},
		{name: "empty email", email: "", pass: "secret", role: domain.RoleUser, wantErr: service.ErrInvalidInput},
		{name: "empty password", email: "user@example.com", pass: "", role: domain.RoleUser, wantErr: service.ErrInvalidInput},
		{name: "invalid role", email: "user@example.com", pass: "secret", role: domain.Role("guest"), wantErr: service.ErrInvalidInput},
		{
			name:  "duplicate email",
			email: "user@example.com",
			pass:  "secret",
			role:  domain.RoleUser,
			setup: func(users *servicemocks.UserRepository) {
				users.On("CreateUser", mock.Anything, mock.Anything, mock.Anything).Return(domain.User{}, &pgconn.PgError{Code: "23505"}).Once()
			},
			wantErr: service.ErrEmailAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := servicemocks.NewUserRepository(t)
			svc := newServiceForUnit(
				users,
				servicemocks.NewRoomRepository(t),
				servicemocks.NewScheduleRepository(t),
				servicemocks.NewSlotRepository(t),
				servicemocks.NewBookingRepository(t),
				servicemocks.NewSessionRepository(t),
				servicemocks.NewTxManager(t),
				servicemocks.NewTokenIssuer(t),
				conferencemocks.NewProvider(t),
			)

			if tt.setup != nil {
				tt.setup(users)
			}

			got, err := svc.Register(context.Background(), tt.email, tt.pass, tt.role)
			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr != nil {
				return
			}
			if tt.assert != nil {
				tt.assert(t, got)
			}
		})
	}
}

func TestLogin(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.DefaultCost)
	require.NoError(t, err)
	user := domain.User{ID: uuid.New(), Email: "user@example.com", Role: domain.RoleUser, PasswordHash: ptr(string(hash))}

	tests := []struct {
		name      string
		email     string
		pass      string
		setup     func(*servicemocks.UserRepository, *servicemocks.TokenIssuer, *servicemocks.SessionRepository)
		wantToken string
		wantErr   error
		anyErr    bool
	}{
		{
			name:  "success",
			email: "user@example.com",
			pass:  "secret",
			setup: func(users *servicemocks.UserRepository, jwt *servicemocks.TokenIssuer, sessions *servicemocks.SessionRepository) {
				users.On("GetUserByEmail", mock.Anything, "user@example.com").Return(user, nil).Once()
				jwt.On("Sign", user.ID, user.Role).Return("signed-token", nil).Once()
				sessions.On("CreateSession", mock.Anything, user.ID, "signed-token", mock.AnythingOfType("time.Time")).Return(nil).Once()
			},
			wantToken: "signed-token",
		},
		{
			name:  "user not found",
			email: "missing@example.com",
			pass:  "secret",
			setup: func(users *servicemocks.UserRepository, jwt *servicemocks.TokenIssuer, sessions *servicemocks.SessionRepository) {
				users.On("GetUserByEmail", mock.Anything, "missing@example.com").Return(domain.User{}, pgx.ErrNoRows).Once()
			},
			wantErr: service.ErrInvalidCredentials,
		},
		{
			name:  "missing password hash",
			email: "empty-hash@example.com",
			pass:  "secret",
			setup: func(users *servicemocks.UserRepository, jwt *servicemocks.TokenIssuer, sessions *servicemocks.SessionRepository) {
				users.On("GetUserByEmail", mock.Anything, "empty-hash@example.com").Return(domain.User{ID: uuid.New(), Email: "empty-hash@example.com", Role: domain.RoleUser}, nil).Once()
			},
			wantErr: service.ErrInvalidCredentials,
		},
		{
			name:  "wrong password",
			email: "wrong-pass@example.com",
			pass:  "wrong",
			setup: func(users *servicemocks.UserRepository, jwt *servicemocks.TokenIssuer, sessions *servicemocks.SessionRepository) {
				users.On("GetUserByEmail", mock.Anything, "wrong-pass@example.com").Return(domain.User{
					ID:           uuid.New(),
					Email:        "wrong-pass@example.com",
					Role:         domain.RoleUser,
					PasswordHash: ptr(string(hash)),
				}, nil).Once()
			},
			wantErr: service.ErrInvalidCredentials,
		},
		{
			name:  "signer error",
			email: "user@example.com",
			pass:  "secret",
			setup: func(users *servicemocks.UserRepository, jwt *servicemocks.TokenIssuer, sessions *servicemocks.SessionRepository) {
				users.On("GetUserByEmail", mock.Anything, "user@example.com").Return(user, nil).Once()
				jwt.On("Sign", user.ID, user.Role).Return("", errors.New("sign failed")).Once()
			},
			anyErr: true,
		},
		{
			name:  "session error",
			email: "user@example.com",
			pass:  "secret",
			setup: func(users *servicemocks.UserRepository, jwt *servicemocks.TokenIssuer, sessions *servicemocks.SessionRepository) {
				users.On("GetUserByEmail", mock.Anything, "user@example.com").Return(user, nil).Once()
				jwt.On("Sign", user.ID, user.Role).Return("signed-token", nil).Once()
				sessions.On("CreateSession", mock.Anything, user.ID, "signed-token", mock.AnythingOfType("time.Time")).Return(errors.New("session failed")).Once()
			},
			anyErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := servicemocks.NewUserRepository(t)
			sessions := servicemocks.NewSessionRepository(t)
			jwt := servicemocks.NewTokenIssuer(t)
			svc := newServiceForUnit(
				users,
				servicemocks.NewRoomRepository(t),
				servicemocks.NewScheduleRepository(t),
				servicemocks.NewSlotRepository(t),
				servicemocks.NewBookingRepository(t),
				sessions,
				servicemocks.NewTxManager(t),
				jwt,
				conferencemocks.NewProvider(t),
			)

			tt.setup(users, jwt, sessions)

			token, err := svc.Login(context.Background(), tt.email, tt.pass)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else if tt.anyErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.wantErr != nil || tt.anyErr {
				require.Empty(t, token)
				return
			}
			require.Equal(t, tt.wantToken, token)
		})
	}
}

func ptr[T any](v T) *T {
	return &v
}
