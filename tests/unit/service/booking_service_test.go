package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
	"github.com/avito-internships/test-backend-1-ot4u/internal/service"
	conferencemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/conference"
	servicemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/service"
)

func TestValidatePagination(t *testing.T) {
	tests := []struct {
		name    string
		page    int
		size    int
		wantErr error
	}{
		{name: "valid", page: 1, size: 20},
		{name: "invalid page", page: 0, size: 20, wantErr: service.ErrInvalidInput},
		{name: "invalid page size", page: 1, size: 101, wantErr: service.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidatePagination(tt.page, tt.size)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestCreateBooking(t *testing.T) {
	tests := []struct {
		name    string
		role    domain.Role
		setup   func(*servicemocks.SlotRepository, *servicemocks.BookingRepository, *servicemocks.TxManager, *servicemocks.TxRepositories, *conferencemocks.Provider, uuid.UUID, uuid.UUID)
		wantErr error
		anyErr  bool
		check   func(*testing.T, domain.Booking)
	}{
		{
			name:    "forbidden role",
			role:    domain.RoleAdmin,
			wantErr: service.ErrForbidden,
		},
		{
			name: "success",
			role: domain.RoleUser,
			setup: func(slots *servicemocks.SlotRepository, bookings *servicemocks.BookingRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, conf *conferencemocks.Provider, userID uuid.UUID, slotID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Slots").Return(slots).Twice()
				txRepos.On("Bookings").Return(bookings).Once()
				slots.On("GetSlotByIDForUpdate", mock.Anything, slotID).Return(domain.Slot{ID: slotID, Start: time.Now().UTC().Add(time.Hour)}, nil).Once()
				slots.On("HasActiveBookingForSlot", mock.Anything, slotID).Return(false, nil).Once()
				bookings.On("CreateBooking", mock.Anything, mock.MatchedBy(func(b domain.Booking) bool {
					return b.SlotID == slotID && b.UserID == userID && b.Status == domain.BookingActive
				})).Return(func(_ context.Context, b domain.Booking) domain.Booking { return b }, nil).Once()
			},
			check: func(t *testing.T, got domain.Booking) {
				require.Equal(t, domain.BookingActive, got.Status)
			},
		},
		{
			name: "success with conference link",
			role: domain.RoleUser,
			setup: func(slots *servicemocks.SlotRepository, bookings *servicemocks.BookingRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, conf *conferencemocks.Provider, userID uuid.UUID, slotID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Slots").Return(slots).Twice()
				txRepos.On("Bookings").Return(bookings).Once()
				slots.On("GetSlotByIDForUpdate", mock.Anything, slotID).Return(domain.Slot{ID: slotID, Start: time.Now().UTC().Add(time.Hour)}, nil).Once()
				slots.On("HasActiveBookingForSlot", mock.Anything, slotID).Return(false, nil).Once()
				conf.On("CreateConferenceLink", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return("https://conference.local/1", nil).Once()
				bookings.On("CreateBooking", mock.Anything, mock.MatchedBy(func(b domain.Booking) bool {
					return b.ConferenceLink != nil && *b.ConferenceLink == "https://conference.local/1"
				})).Return(func(_ context.Context, b domain.Booking) domain.Booking { return b }, nil).Once()
			},
			check: func(t *testing.T, got domain.Booking) {
				require.NotNil(t, got.ConferenceLink)
			},
		},
		{
			name: "slot not found",
			role: domain.RoleUser,
			setup: func(slots *servicemocks.SlotRepository, bookings *servicemocks.BookingRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, conf *conferencemocks.Provider, userID uuid.UUID, slotID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Slots").Return(slots).Once()
				slots.On("GetSlotByIDForUpdate", mock.Anything, slotID).Return(domain.Slot{}, pgx.ErrNoRows).Once()
			},
			wantErr: service.ErrSlotNotFound,
		},
		{
			name: "past slot",
			role: domain.RoleUser,
			setup: func(slots *servicemocks.SlotRepository, bookings *servicemocks.BookingRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, conf *conferencemocks.Provider, userID uuid.UUID, slotID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Slots").Return(slots).Once()
				slots.On("GetSlotByIDForUpdate", mock.Anything, slotID).Return(domain.Slot{ID: slotID, Start: time.Now().UTC().Add(-time.Hour)}, nil).Once()
			},
			wantErr: service.ErrPastSlot,
		},
		{
			name: "taken slot",
			role: domain.RoleUser,
			setup: func(slots *servicemocks.SlotRepository, bookings *servicemocks.BookingRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, conf *conferencemocks.Provider, userID uuid.UUID, slotID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Slots").Return(slots).Twice()
				slots.On("GetSlotByIDForUpdate", mock.Anything, slotID).Return(domain.Slot{ID: slotID, Start: time.Now().UTC().Add(time.Hour)}, nil).Once()
				slots.On("HasActiveBookingForSlot", mock.Anything, slotID).Return(true, nil).Once()
			},
			wantErr: service.ErrSlotAlreadyBooked,
		},
		{
			name: "conference provider error",
			role: domain.RoleUser,
			setup: func(slots *servicemocks.SlotRepository, bookings *servicemocks.BookingRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, conf *conferencemocks.Provider, userID uuid.UUID, slotID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Slots").Return(slots).Twice()
				slots.On("GetSlotByIDForUpdate", mock.Anything, slotID).Return(domain.Slot{ID: slotID, Start: time.Now().UTC().Add(time.Hour)}, nil).Once()
				slots.On("HasActiveBookingForSlot", mock.Anything, slotID).Return(false, nil).Once()
				conf.On("CreateConferenceLink", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return("", errors.New("unavailable")).Once()
			},
			anyErr: true,
		},
		{
			name: "unique violation",
			role: domain.RoleUser,
			setup: func(slots *servicemocks.SlotRepository, bookings *servicemocks.BookingRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, conf *conferencemocks.Provider, userID uuid.UUID, slotID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Slots").Return(slots).Twice()
				txRepos.On("Bookings").Return(bookings).Once()
				slots.On("GetSlotByIDForUpdate", mock.Anything, slotID).Return(domain.Slot{ID: slotID, Start: time.Now().UTC().Add(time.Hour)}, nil).Once()
				slots.On("HasActiveBookingForSlot", mock.Anything, slotID).Return(false, nil).Once()
				bookings.On("CreateBooking", mock.Anything, mock.Anything).Return(domain.Booking{}, &pgconn.PgError{Code: "23505"}).Once()
			},
			wantErr: service.ErrSlotAlreadyBooked,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := uuid.New()
			slotID := uuid.New()
			slots := servicemocks.NewSlotRepository(t)
			bookings := servicemocks.NewBookingRepository(t)
			tx := servicemocks.NewTxManager(t)
			txRepos := servicemocks.NewTxRepositories(t)
			conf := conferencemocks.NewProvider(t)
			svc := newServiceForUnit(
				servicemocks.NewUserRepository(t),
				servicemocks.NewRoomRepository(t),
				servicemocks.NewScheduleRepository(t),
				slots,
				bookings,
				servicemocks.NewSessionRepository(t),
				tx,
				servicemocks.NewTokenIssuer(t),
				conf,
			)

			if tt.setup != nil {
				tt.setup(slots, bookings, tx, txRepos, conf, userID, slotID)
			}

			got, err := svc.CreateBooking(context.Background(), userID, tt.role, slotID, tt.name == "success with conference link" || tt.name == "conference provider error")
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else if tt.anyErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.wantErr == nil && !tt.anyErr && tt.check != nil {
				tt.check(t, got)
			}
			if tt.anyErr {
				require.Contains(t, err.Error(), "conference service")
			}
		})
	}
}

func TestListBookingsAndMyBookings(t *testing.T) {
	tests := []struct {
		name    string
		role    domain.Role
		page    int
		size    int
		setup   func(*servicemocks.BookingRepository, uuid.UUID)
		wantErr error
		check   func(*testing.T, []domain.Booking, domain.Pagination)
	}{
		{
			name: "admin list success",
			role: domain.RoleAdmin,
			page: 1,
			size: 20,
			setup: func(bookings *servicemocks.BookingRepository, userID uuid.UUID) {
				bookings.On("CountBookings", mock.Anything).Return(int64(2), nil).Once()
				bookings.On("ListBookingsPaginated", mock.Anything, int32(20), int32(0)).Return([]domain.Booking{{ID: uuid.New()}, {ID: uuid.New()}}, nil).Once()
			},
			check: func(t *testing.T, rows []domain.Booking, pag domain.Pagination) {
				require.Len(t, rows, 2)
				require.Equal(t, int64(2), pag.Total)
			},
		},
		{
			name:    "admin list invalid pagination",
			role:    domain.RoleAdmin,
			page:    0,
			size:    20,
			wantErr: service.ErrInvalidInput,
		},
		{
			name: "my bookings success",
			role: domain.RoleUser,
			setup: func(bookings *servicemocks.BookingRepository, userID uuid.UUID) {
				bookings.On("ListUserFutureBookings", mock.Anything, userID).Return([]domain.Booking{{ID: uuid.New()}}, nil).Once()
			},
			check: func(t *testing.T, rows []domain.Booking, pag domain.Pagination) {
				require.Len(t, rows, 1)
			},
		},
		{
			name:    "my bookings forbidden",
			role:    domain.RoleAdmin,
			wantErr: service.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := uuid.New()
			bookings := servicemocks.NewBookingRepository(t)
			svc := newServiceForUnit(
				servicemocks.NewUserRepository(t),
				servicemocks.NewRoomRepository(t),
				servicemocks.NewScheduleRepository(t),
				servicemocks.NewSlotRepository(t),
				bookings,
				servicemocks.NewSessionRepository(t),
				servicemocks.NewTxManager(t),
				servicemocks.NewTokenIssuer(t),
				conferencemocks.NewProvider(t),
			)

			if tt.setup != nil {
				tt.setup(bookings, userID)
			}

			if tt.name == "admin list success" || tt.name == "admin list invalid pagination" {
				rows, pag, err := svc.ListBookingsAdmin(context.Background(), tt.page, tt.size)
				require.ErrorIs(t, err, tt.wantErr)
				if tt.wantErr == nil && tt.check != nil {
					tt.check(t, rows, pag)
				}
				return
			}

			rows, err := svc.ListMyBookings(context.Background(), userID, tt.role)
			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr == nil && tt.check != nil {
				tt.check(t, rows, domain.Pagination{})
			}
		})
	}
}

func TestCancelBooking(t *testing.T) {
	tests := []struct {
		name    string
		role    domain.Role
		setup   func(*servicemocks.BookingRepository, *servicemocks.TxManager, *servicemocks.TxRepositories, uuid.UUID, uuid.UUID)
		wantErr error
		check   func(*testing.T, domain.Booking)
	}{
		{
			name:    "forbidden role",
			role:    domain.RoleAdmin,
			wantErr: service.ErrForbidden,
		},
		{
			name: "booking not found",
			role: domain.RoleUser,
			setup: func(bookings *servicemocks.BookingRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, userID uuid.UUID, bookingID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Bookings").Return(bookings).Once()
				bookings.On("GetBookingByIDForUpdate", mock.Anything, bookingID).Return(domain.Booking{}, pgx.ErrNoRows).Once()
			},
			wantErr: service.ErrBookingNotFound,
		},
		{
			name: "foreign booking",
			role: domain.RoleUser,
			setup: func(bookings *servicemocks.BookingRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, userID uuid.UUID, bookingID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Bookings").Return(bookings).Once()
				bookings.On("GetBookingByIDForUpdate", mock.Anything, bookingID).Return(domain.Booking{ID: bookingID, UserID: uuid.New()}, nil).Once()
			},
			wantErr: service.ErrCannotCancelOthers,
		},
		{
			name: "success",
			role: domain.RoleUser,
			setup: func(bookings *servicemocks.BookingRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, userID uuid.UUID, bookingID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Bookings").Return(bookings).Twice()
				bookings.On("GetBookingByIDForUpdate", mock.Anything, bookingID).Return(domain.Booking{ID: bookingID, UserID: userID}, nil).Once()
				bookings.On("CancelBooking", mock.Anything, bookingID).Return(domain.Booking{ID: bookingID, UserID: userID, Status: domain.BookingCancelled}, nil).Once()
			},
			check: func(t *testing.T, got domain.Booking) {
				require.Equal(t, domain.BookingCancelled, got.Status)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := uuid.New()
			bookingID := uuid.New()
			bookings := servicemocks.NewBookingRepository(t)
			tx := servicemocks.NewTxManager(t)
			txRepos := servicemocks.NewTxRepositories(t)
			svc := newServiceForUnit(
				servicemocks.NewUserRepository(t),
				servicemocks.NewRoomRepository(t),
				servicemocks.NewScheduleRepository(t),
				servicemocks.NewSlotRepository(t),
				bookings,
				servicemocks.NewSessionRepository(t),
				tx,
				servicemocks.NewTokenIssuer(t),
				conferencemocks.NewProvider(t),
			)

			if tt.setup != nil {
				tt.setup(bookings, tx, txRepos, userID, bookingID)
			}

			got, err := svc.CancelBooking(context.Background(), userID, tt.role, bookingID)
			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr == nil && tt.check != nil {
				tt.check(t, got)
			}
		})
	}
}
