package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-ot4u/internal/config"
	"github.com/avito-internships/test-backend-1-ot4u/internal/service"
	conferencemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/conference"
	servicemocks "github.com/avito-internships/test-backend-1-ot4u/tests/mocks/service"
	"github.com/stretchr/testify/mock"
)

func newServiceForUnit(
	users *servicemocks.UserRepository,
	rooms *servicemocks.RoomRepository,
	schedules *servicemocks.ScheduleRepository,
	slots *servicemocks.SlotRepository,
	bookings *servicemocks.BookingRepository,
	sessions *servicemocks.SessionRepository,
	tx *servicemocks.TxManager,
	jwt *servicemocks.TokenIssuer,
	conf *conferencemocks.Provider,
) *service.Service {
	return service.New(service.Dependencies{
		Users:      users,
		Rooms:      rooms,
		Schedules:  schedules,
		Slots:      slots,
		Bookings:   bookings,
		Sessions:   sessions,
		Tx:         tx,
		JWT:        jwt,
		Config:     config.Config{JWTTTL: time.Hour, SlotGenerationDays: 7},
		Conference: conf,
	})
}

func runTx(t *testing.T, tx *servicemocks.TxManager, repos *servicemocks.TxRepositories) {
	t.Helper()
	tx.On("WithinTransaction", context.Background(), mock.Anything).
		Return(func(ctx context.Context, fn func(context.Context, service.TxRepositories) error) error {
			return fn(ctx, repos)
		})
}
