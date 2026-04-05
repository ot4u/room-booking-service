package repository

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/avito-internships/test-backend-1-ot4u/internal/database/sqlc"
	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

func roomFromRow(r sqlc.Room) domain.Room {
	out := domain.Room{
		ID:        r.ID,
		Name:      r.Name,
		CreatedAt: tsToTime(r.CreatedAt),
	}
	if r.Description.Valid {
		s := r.Description.String
		out.Description = &s
	}
	if r.Capacity.Valid {
		c := int(r.Capacity.Int32)
		out.Capacity = &c
	}
	return out
}

func userFromRow(u sqlc.User) domain.User {
	out := domain.User{
		ID:        u.ID,
		Email:     u.Email,
		Role:      domain.Role(u.Role),
		CreatedAt: tsToTime(u.CreatedAt),
	}
	if u.PasswordHash.Valid {
		s := u.PasswordHash.String
		out.PasswordHash = &s
	}
	return out
}

func scheduleFromRow(s sqlc.Schedule) domain.Schedule {
	days := make([]int, 0, len(s.DaysOfWeek))
	for _, d := range s.DaysOfWeek {
		days = append(days, int(d))
	}
	return domain.Schedule{
		ID:         s.ID,
		RoomID:     s.RoomID,
		DaysOfWeek: days,
		StartTime:  formatClock(s.StartTime),
		EndTime:    formatClock(s.EndTime),
		CreatedAt:  tsToTime(s.CreatedAt),
	}
}

func slotFromRow(s sqlc.Slot) domain.Slot {
	return domain.Slot{
		ID:        s.ID,
		RoomID:    s.RoomID,
		Start:     tsToTime(s.StartTime),
		End:       tsToTime(s.EndTime),
		CreatedAt: tsToTime(s.CreatedAt),
	}
}

func bookingFromRow(b sqlc.Booking) domain.Booking {
	out := domain.Booking{
		ID:        b.ID,
		SlotID:    b.SlotID,
		UserID:    b.UserID,
		Status:    domain.BookingStatus(b.Status),
		CreatedAt: tsToTime(b.CreatedAt),
	}
	if b.ConferenceLink.Valid {
		s := b.ConferenceLink.String
		out.ConferenceLink = &s
	}
	return out
}

func tsToTime(t pgtype.Timestamp) time.Time {
	if !t.Valid {
		return time.Time{}
	}
	return t.Time
}

func formatClock(t pgtype.Time) string {
	if !t.Valid {
		return ""
	}
	d := time.Duration(t.Microseconds) * time.Microsecond
	utc := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC).Add(d)
	return utc.Format("15:04")
}
