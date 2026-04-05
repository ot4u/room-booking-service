package handler

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

type AuthUseCase interface {
	Register(ctx context.Context, email, password string, role domain.Role) (domain.User, error)
	Login(ctx context.Context, email, password string) (string, error)
	DummyLogin(ctx context.Context, role domain.Role) (string, error)
}

type RoomUseCase interface {
	ListRooms(ctx context.Context) ([]domain.Room, error)
	CreateRoom(ctx context.Context, name string, description *string, capacity *int) (domain.Room, error)
}

type ScheduleUseCase interface {
	CreateSchedule(ctx context.Context, roomID uuid.UUID, days []int, startStr, endStr string) (domain.Schedule, error)
}

type SlotUseCase interface {
	ListAvailableSlots(ctx context.Context, roomID uuid.UUID, dateUTC time.Time) ([]domain.Slot, error)
}

type BookingUseCase interface {
	CreateBooking(ctx context.Context, userID uuid.UUID, role domain.Role, slotID uuid.UUID, wantConference bool) (domain.Booking, error)
	ListBookingsAdmin(ctx context.Context, page, pageSize int) ([]domain.Booking, domain.Pagination, error)
	ListMyBookings(ctx context.Context, userID uuid.UUID, role domain.Role) ([]domain.Booking, error)
	CancelBooking(ctx context.Context, userID uuid.UUID, role domain.Role, bookingID uuid.UUID) (domain.Booking, error)
}

type UseCases struct {
	Auth      AuthUseCase
	Rooms     RoomUseCase
	Schedules ScheduleUseCase
	Slots     SlotUseCase
	Bookings  BookingUseCase
}
