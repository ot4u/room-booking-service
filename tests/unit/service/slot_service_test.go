package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
	"github.com/avito-internships/test-backend-1-ot4u/internal/service"
	conferencemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/conference"
	servicemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/service"
)

func TestListAvailableSlots(t *testing.T) {
	day := time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		roomID  uuid.UUID
		setup   func(*servicemocks.RoomRepository, *servicemocks.ScheduleRepository, *servicemocks.SlotRepository, uuid.UUID)
		wantErr error
		check   func(*testing.T, []domain.Slot)
	}{
		{
			name:   "returns empty without schedule",
			roomID: uuid.New(),
			setup: func(rooms *servicemocks.RoomRepository, schedules *servicemocks.ScheduleRepository, slots *servicemocks.SlotRepository, roomID uuid.UUID) {
				rooms.On("GetRoomByID", mock.Anything, roomID).Return(domain.Room{ID: roomID}, nil).Once()
				schedules.On("GetScheduleByRoomID", mock.Anything, roomID).Return(domain.Schedule{}, pgx.ErrNoRows).Once()
			},
			check: func(t *testing.T, got []domain.Slot) {
				require.Empty(t, got)
			},
		},
		{
			name:    "room not found",
			roomID:  uuid.New(),
			wantErr: service.ErrRoomNotFound,
			setup: func(rooms *servicemocks.RoomRepository, schedules *servicemocks.ScheduleRepository, slots *servicemocks.SlotRepository, roomID uuid.UUID) {
				rooms.On("GetRoomByID", mock.Anything, roomID).Return(domain.Room{}, pgx.ErrNoRows).Once()
			},
		},
		{
			name:   "returns repository data",
			roomID: uuid.New(),
			setup: func(rooms *servicemocks.RoomRepository, schedules *servicemocks.ScheduleRepository, slots *servicemocks.SlotRepository, roomID uuid.UUID) {
				rooms.On("GetRoomByID", mock.Anything, roomID).Return(domain.Room{ID: roomID}, nil).Once()
				schedules.On("GetScheduleByRoomID", mock.Anything, roomID).Return(domain.Schedule{RoomID: roomID}, nil).Once()
				slots.On("ListSlotsByRoomAndDate", mock.Anything, roomID, day).Return([]domain.Slot{{ID: uuid.New()}}, nil).Once()
			},
			check: func(t *testing.T, got []domain.Slot) {
				require.Len(t, got, 1)
			},
		},
		{
			name:   "room repository error",
			roomID: uuid.New(),
			setup: func(rooms *servicemocks.RoomRepository, schedules *servicemocks.ScheduleRepository, slots *servicemocks.SlotRepository, roomID uuid.UUID) {
				rooms.On("GetRoomByID", mock.Anything, roomID).Return(domain.Room{}, errors.New("rooms failed")).Once()
			},
			check:   func(t *testing.T, got []domain.Slot) {},
			wantErr: errors.New("rooms failed"),
		},
		{
			name:   "schedule repository error",
			roomID: uuid.New(),
			setup: func(rooms *servicemocks.RoomRepository, schedules *servicemocks.ScheduleRepository, slots *servicemocks.SlotRepository, roomID uuid.UUID) {
				rooms.On("GetRoomByID", mock.Anything, roomID).Return(domain.Room{ID: roomID}, nil).Once()
				schedules.On("GetScheduleByRoomID", mock.Anything, roomID).Return(domain.Schedule{}, errors.New("schedule failed")).Once()
			},
			wantErr: errors.New("schedule failed"),
		},
		{
			name:   "slot repository error",
			roomID: uuid.New(),
			setup: func(rooms *servicemocks.RoomRepository, schedules *servicemocks.ScheduleRepository, slots *servicemocks.SlotRepository, roomID uuid.UUID) {
				rooms.On("GetRoomByID", mock.Anything, roomID).Return(domain.Room{ID: roomID}, nil).Once()
				schedules.On("GetScheduleByRoomID", mock.Anything, roomID).Return(domain.Schedule{RoomID: roomID}, nil).Once()
				slots.On("ListSlotsByRoomAndDate", mock.Anything, roomID, day).Return(nil, errors.New("slots failed")).Once()
			},
			wantErr: errors.New("slots failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rooms := servicemocks.NewRoomRepository(t)
			schedules := servicemocks.NewScheduleRepository(t)
			slots := servicemocks.NewSlotRepository(t)
			svc := newServiceForUnit(
				servicemocks.NewUserRepository(t),
				rooms,
				schedules,
				slots,
				servicemocks.NewBookingRepository(t),
				servicemocks.NewSessionRepository(t),
				servicemocks.NewTxManager(t),
				servicemocks.NewTokenIssuer(t),
				conferencemocks.NewProvider(t),
			)

			tt.setup(rooms, schedules, slots, tt.roomID)

			got, err := svc.ListAvailableSlots(context.Background(), tt.roomID, day)
			if tt.wantErr != nil {
				require.EqualError(t, err, tt.wantErr.Error())
				return
			}
			require.NoError(t, err)
			if tt.check != nil {
				tt.check(t, got)
			}
		})
	}
}

func TestGenerateSlots(t *testing.T) {
	roomID := uuid.New()
	from := time.Date(2026, 3, 23, 0, 0, 0, 0, time.UTC)
	to := from

	tests := []struct {
		name      string
		start     time.Duration
		end       time.Duration
		wantLen   int
		expectErr bool
	}{
		{name: "success", start: 9 * time.Hour, end: 10 * time.Hour, wantLen: 2},
		{name: "invalid range", start: 10 * time.Hour, end: 9 * time.Hour, expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.GenerateSlots(roomID, []int{1}, tt.start, tt.end, from, to)
			if tt.expectErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Len(t, got, tt.wantLen)
			require.Equal(t, roomID, got[0].RoomID)
		})
	}
}
