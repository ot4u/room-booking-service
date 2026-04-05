package handler

import (
	"time"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

// toUser преобразует доменного пользователя в DTO ответа API.
func toUser(u domain.User) UserResponse {
	ts := u.CreatedAt.UTC().Format(time.RFC3339)
	return UserResponse{
		ID:        u.ID.String(),
		Email:     u.Email,
		Role:      string(u.Role),
		CreatedAt: &ts,
	}
}

// toRoom преобразует комнату в DTO ответа.
func toRoom(r domain.Room) RoomResponse {
	ts := r.CreatedAt.UTC().Format(time.RFC3339)
	return RoomResponse{
		ID:          r.ID.String(),
		Name:        r.Name,
		Description: r.Description,
		Capacity:    r.Capacity,
		CreatedAt:   &ts,
	}
}

// toSchedule — расписание в формате API.
func toSchedule(s domain.Schedule) ScheduleResponse {
	return ScheduleResponse{
		ID:         s.ID.String(),
		RoomID:     s.RoomID.String(),
		DaysOfWeek: s.DaysOfWeek,
		StartTime:  s.StartTime,
		EndTime:    s.EndTime,
	}
}

// toSlot — слот с датами в RFC3339 UTC.
func toSlot(s domain.Slot) SlotResponse {
	return SlotResponse{
		ID:     s.ID.String(),
		RoomID: s.RoomID.String(),
		Start:  s.Start.UTC().Format(time.RFC3339),
		End:    s.End.UTC().Format(time.RFC3339),
	}
}

// toBooking — бронь в формате API.
func toBooking(b domain.Booking) BookingResponse {
	ts := b.CreatedAt.UTC().Format(time.RFC3339)
	return BookingResponse{
		ID:             b.ID.String(),
		SlotID:         b.SlotID.String(),
		UserID:         b.UserID.String(),
		Status:         string(b.Status),
		ConferenceLink: b.ConferenceLink,
		CreatedAt:      &ts,
	}
}
