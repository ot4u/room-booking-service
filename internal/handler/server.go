package handler

import contract "github.com/avito-internships/test-backend-1-ot4u/api"

// Server реализует ServerInterface (api.gen.go) и делегирует бизнес-логику в AppService.
type Server struct {
	auth      AuthUseCase
	rooms     RoomUseCase
	schedules ScheduleUseCase
	slots     SlotUseCase
	bookings  BookingUseCase
}

// NewServer собирает HTTP-адаптер с внедрённым прикладным сервисом.
func NewServer(uc UseCases) *Server {
	return &Server{
		auth:      uc.Auth,
		rooms:     uc.Rooms,
		schedules: uc.Schedules,
		slots:     uc.Slots,
		bookings:  uc.Bookings,
	}
}

var _ contract.ServerInterface = (*Server)(nil)
