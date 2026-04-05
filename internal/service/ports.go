package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

type TokenIssuer interface {
	Sign(userID uuid.UUID, role domain.Role) (string, error)
}

type UserRepository interface {
	CreateUser(ctx context.Context, u domain.User, passwordHash *string) (domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error)
}

type RoomRepository interface {
	CreateRoom(ctx context.Context, room domain.Room) (domain.Room, error)
	GetRoomByID(ctx context.Context, id uuid.UUID) (domain.Room, error)
	ListRooms(ctx context.Context) ([]domain.Room, error)
}

type ScheduleRepository interface {
	CreateSchedule(ctx context.Context, s domain.Schedule, start, end pgtype.Time) (domain.Schedule, error)
	GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (domain.Schedule, error)
}

type SlotRepository interface {
	BulkCreateSlots(ctx context.Context, ids []uuid.UUID, roomID uuid.UUID, starts []time.Time, ends []time.Time) error
	ListSlotsByRoomAndDate(ctx context.Context, roomID uuid.UUID, dayUTC time.Time) ([]domain.Slot, error)
	GetSlotByID(ctx context.Context, id uuid.UUID) (domain.Slot, error)
	GetSlotByIDForUpdate(ctx context.Context, id uuid.UUID) (domain.Slot, error)
	HasActiveBookingForSlot(ctx context.Context, slotID uuid.UUID) (bool, error)
}

type BookingRepository interface {
	CreateBooking(ctx context.Context, b domain.Booking) (domain.Booking, error)
	GetBookingByID(ctx context.Context, id uuid.UUID) (domain.Booking, error)
	GetBookingByIDForUpdate(ctx context.Context, id uuid.UUID) (domain.Booking, error)
	CancelBooking(ctx context.Context, id uuid.UUID) (domain.Booking, error)
	ListBookingsPaginated(ctx context.Context, limit, offset int32) ([]domain.Booking, error)
	CountBookings(ctx context.Context) (int64, error)
	ListUserFutureBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
}

type SessionRepository interface {
	CreateSession(ctx context.Context, userID uuid.UUID, token string, expiresAt time.Time) error
	HasSession(ctx context.Context, userID uuid.UUID, token string) (bool, error)
}

type TxRepositories interface {
	Users() UserRepository
	Rooms() RoomRepository
	Schedules() ScheduleRepository
	Slots() SlotRepository
	Bookings() BookingRepository
	Sessions() SessionRepository
}

type TxManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context, repos TxRepositories) error) error
}
