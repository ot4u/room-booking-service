package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
	"github.com/avito-internships/test-backend-1-ot4u/internal/service"
	conferencemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/conference"
	servicemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/service"
)

func TestListRooms(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*servicemocks.RoomRepository)
		check func(*testing.T, []domain.Room, error)
	}{
		{
			name: "returns repository data",
			setup: func(rooms *servicemocks.RoomRepository) {
				rooms.On("ListRooms", mock.Anything).Return([]domain.Room{{ID: uuid.New(), Name: "Room A"}}, nil).Once()
			},
			check: func(t *testing.T, got []domain.Room, err error) {
				require.NoError(t, err)
				require.Len(t, got, 1)
				require.Equal(t, "Room A", got[0].Name)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rooms := servicemocks.NewRoomRepository(t)
			svc := newServiceForUnit(
				servicemocks.NewUserRepository(t),
				rooms,
				servicemocks.NewScheduleRepository(t),
				servicemocks.NewSlotRepository(t),
				servicemocks.NewBookingRepository(t),
				servicemocks.NewSessionRepository(t),
				servicemocks.NewTxManager(t),
				servicemocks.NewTokenIssuer(t),
				conferencemocks.NewProvider(t),
			)

			tt.setup(rooms)
			got, err := svc.ListRooms(context.Background())
			tt.check(t, got, err)
		})
	}
}

func TestCreateRoom(t *testing.T) {
	tests := []struct {
		name    string
		room    string
		desc    *string
		cap     *int
		setup   func(*servicemocks.RoomRepository)
		wantErr error
		check   func(*testing.T, domain.Room)
	}{
		{
			name:    "validates empty name",
			room:    "",
			wantErr: service.ErrInvalidInput,
		},
		{
			name: "success",
			room: "Room A",
			desc: ptr("Quiet room"),
			cap:  ptr(6),
			setup: func(rooms *servicemocks.RoomRepository) {
				rooms.On("CreateRoom", mock.Anything, mock.MatchedBy(func(r domain.Room) bool {
					return r.ID != uuid.Nil && r.Name == "Room A" && *r.Description == "Quiet room" && *r.Capacity == 6
				})).Return(func(_ context.Context, r domain.Room) domain.Room {
					return r
				}, nil).Once()
			},
			check: func(t *testing.T, got domain.Room) {
				require.Equal(t, "Room A", got.Name)
				require.NotNil(t, got.Description)
				require.NotNil(t, got.Capacity)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rooms := servicemocks.NewRoomRepository(t)
			svc := newServiceForUnit(
				servicemocks.NewUserRepository(t),
				rooms,
				servicemocks.NewScheduleRepository(t),
				servicemocks.NewSlotRepository(t),
				servicemocks.NewBookingRepository(t),
				servicemocks.NewSessionRepository(t),
				servicemocks.NewTxManager(t),
				servicemocks.NewTokenIssuer(t),
				conferencemocks.NewProvider(t),
			)

			if tt.setup != nil {
				tt.setup(rooms)
			}

			got, err := svc.CreateRoom(context.Background(), tt.room, tt.desc, tt.cap)
			require.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr == nil && tt.check != nil {
				tt.check(t, got)
			}
		})
	}
}
