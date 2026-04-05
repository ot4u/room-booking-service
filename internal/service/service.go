// Пакет service реализует бизнес-логику приложения (use cases).
// Транзакции с БД выполняются здесь; репозиторий не открывает транзакции сам.

package service

import (
	"github.com/avito-internships/test-backend-1-ot4u/internal/conference"
	"github.com/avito-internships/test-backend-1-ot4u/internal/config"
)

type Dependencies struct {
	Users      UserRepository
	Rooms      RoomRepository
	Schedules  ScheduleRepository
	Slots      SlotRepository
	Bookings   BookingRepository
	Sessions   SessionRepository
	Tx         TxManager
	JWT        TokenIssuer
	Config     config.Config
	Conference conference.Provider
}

// Service агрегирует репозиторные контракты, JWT, конфигурацию и внешний сервис конференций.
type Service struct {
	users     UserRepository
	rooms     RoomRepository
	schedules ScheduleRepository
	slots     SlotRepository
	bookings  BookingRepository
	sessions  SessionRepository
	tx        TxManager
	jwt       TokenIssuer
	cfg       config.Config
	confSvc   conference.Provider
}

// New создаёт сервис с внедрёнными контрактами (без глобального состояния).
func New(deps Dependencies) *Service {
	return &Service{
		users:     deps.Users,
		rooms:     deps.Rooms,
		schedules: deps.Schedules,
		slots:     deps.Slots,
		bookings:  deps.Bookings,
		sessions:  deps.Sessions,
		tx:        deps.Tx,
		jwt:       deps.JWT,
		cfg:       deps.Config,
		confSvc:   deps.Conference,
	}
}
