package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
	"github.com/avito-internships/test-backend-1-ot4u/internal/service"
	conferencemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/conference"
	servicemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/service"
)

func TestValidateScheduleDays(t *testing.T) {
	tests := []struct {
		name    string
		days    []int
		wantErr error
	}{
		{name: "valid", days: []int{1, 2, 7}},
		{name: "empty", days: nil, wantErr: service.ErrInvalidInput},
		{name: "zero day", days: []int{0}, wantErr: service.ErrInvalidInput},
		{name: "too large day", days: []int{8}, wantErr: service.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateScheduleDays(tt.days)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestCreateSchedule(t *testing.T) {
	tests := []struct {
		name      string
		days      []int
		start     string
		end       string
		roomID    uuid.UUID
		setup     func(*servicemocks.RoomRepository, *servicemocks.ScheduleRepository, *servicemocks.SlotRepository, *servicemocks.TxManager, *servicemocks.TxRepositories, uuid.UUID)
		wantErr   error
		assertion func(*testing.T, domain.Schedule)
	}{
		{
			name:    "invalid days",
			days:    []int{},
			start:   "09:00",
			end:     "10:00",
			roomID:  uuid.New(),
			wantErr: service.ErrInvalidInput,
		},
		{
			name:    "invalid clock",
			days:    []int{1},
			start:   "bad",
			end:     "10:00",
			roomID:  uuid.New(),
			wantErr: service.ErrInvalidInput,
		},
		{
			name:    "invalid range",
			days:    []int{1},
			start:   "10:00",
			end:     "09:00",
			roomID:  uuid.New(),
			wantErr: service.ErrInvalidInput,
		},
		{
			name:   "success",
			days:   []int{1},
			start:  "09:00",
			end:    "10:00",
			roomID: uuid.New(),
			setup: func(rooms *servicemocks.RoomRepository, schedules *servicemocks.ScheduleRepository, slots *servicemocks.SlotRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, roomID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Rooms").Return(rooms).Once()
				txRepos.On("Schedules").Return(schedules).Twice()
				txRepos.On("Slots").Return(slots).Once()
				rooms.On("GetRoomByID", mock.Anything, roomID).Return(domain.Room{ID: roomID}, nil).Once()
				schedules.On("GetScheduleByRoomID", mock.Anything, roomID).Return(domain.Schedule{}, pgx.ErrNoRows).Once()
				schedules.On("CreateSchedule", mock.Anything, mock.MatchedBy(func(s domain.Schedule) bool {
					return s.RoomID == roomID && s.StartTime == "09:00" && s.EndTime == "10:00"
				}), mock.AnythingOfType("pgtype.Time"), mock.AnythingOfType("pgtype.Time")).Return(func(_ context.Context, s domain.Schedule, _, _ pgtype.Time) domain.Schedule {
					return s
				}, nil).Once()
				slots.On("BulkCreateSlots", mock.Anything, mock.Anything, roomID, mock.Anything, mock.Anything).Return(nil).Once()
			},
			assertion: func(t *testing.T, got domain.Schedule) {
				require.NotEqual(t, uuid.Nil, got.ID)
				require.Equal(t, "09:00", got.StartTime)
				require.Equal(t, "10:00", got.EndTime)
			},
		},
		{
			name:   "room not found",
			days:   []int{1},
			start:  "09:00",
			end:    "10:00",
			roomID: uuid.New(),
			setup: func(rooms *servicemocks.RoomRepository, schedules *servicemocks.ScheduleRepository, slots *servicemocks.SlotRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, roomID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Rooms").Return(rooms).Once()
				rooms.On("GetRoomByID", mock.Anything, roomID).Return(domain.Room{}, pgx.ErrNoRows).Once()
			},
			wantErr: service.ErrRoomNotFound,
		},
		{
			name:   "duplicate schedule from repository lookup",
			days:   []int{1},
			start:  "09:00",
			end:    "10:00",
			roomID: uuid.New(),
			setup: func(rooms *servicemocks.RoomRepository, schedules *servicemocks.ScheduleRepository, slots *servicemocks.SlotRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, roomID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Rooms").Return(rooms).Once()
				txRepos.On("Schedules").Return(schedules).Once()
				rooms.On("GetRoomByID", mock.Anything, roomID).Return(domain.Room{ID: roomID}, nil).Once()
				schedules.On("GetScheduleByRoomID", mock.Anything, roomID).Return(domain.Schedule{RoomID: roomID}, nil).Once()
			},
			wantErr: service.ErrScheduleExists,
		},
		{
			name:   "duplicate schedule from unique violation",
			days:   []int{1},
			start:  "09:00",
			end:    "10:00",
			roomID: uuid.New(),
			setup: func(rooms *servicemocks.RoomRepository, schedules *servicemocks.ScheduleRepository, slots *servicemocks.SlotRepository, tx *servicemocks.TxManager, txRepos *servicemocks.TxRepositories, roomID uuid.UUID) {
				runTx(t, tx, txRepos)
				txRepos.On("Rooms").Return(rooms).Once()
				txRepos.On("Schedules").Return(schedules).Twice()
				rooms.On("GetRoomByID", mock.Anything, roomID).Return(domain.Room{ID: roomID}, nil).Once()
				schedules.On("GetScheduleByRoomID", mock.Anything, roomID).Return(domain.Schedule{}, pgx.ErrNoRows).Once()
				schedules.On("CreateSchedule", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(domain.Schedule{}, &pgconn.PgError{Code: "23505"}).Once()
			},
			wantErr: service.ErrScheduleExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rooms := servicemocks.NewRoomRepository(t)
			schedules := servicemocks.NewScheduleRepository(t)
			slots := servicemocks.NewSlotRepository(t)
			tx := servicemocks.NewTxManager(t)
			txRepos := servicemocks.NewTxRepositories(t)
			svc := newServiceForUnit(
				servicemocks.NewUserRepository(t),
				rooms,
				schedules,
				slots,
				servicemocks.NewBookingRepository(t),
				servicemocks.NewSessionRepository(t),
				tx,
				servicemocks.NewTokenIssuer(t),
				conferencemocks.NewProvider(t),
			)

			if tt.setup != nil {
				tt.setup(rooms, schedules, slots, tx, txRepos, tt.roomID)
			}

			got, err := svc.CreateSchedule(context.Background(), tt.roomID, tt.days, tt.start, tt.end)
			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr == nil && tt.assertion != nil {
				tt.assertion(t, got)
			}
		})
	}
}
