package repository

import (
	"context"
	"fmt"
	"math"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/avito-internships/test-backend-1-ot4u/internal/database/sqlc"
	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

func (r *Repository) CreateSchedule(ctx context.Context, s domain.Schedule, start, end pgtype.Time) (domain.Schedule, error) {
	days := make([]int32, len(s.DaysOfWeek))
	for i, d := range s.DaysOfWeek {
		if d < math.MinInt32 || d > math.MaxInt32 {
			return domain.Schedule{}, fmt.Errorf("schedule day out of int32 range")
		}
		days[i] = int32(d)
	}
	row, err := r.q.CreateSchedule(ctx, sqlc.CreateScheduleParams{
		ID:         s.ID,
		RoomID:     s.RoomID,
		DaysOfWeek: days,
		StartTime:  start,
		EndTime:    end,
	})
	if err != nil {
		return domain.Schedule{}, err
	}
	return scheduleFromRow(row), nil
}

func (r *Repository) GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (domain.Schedule, error) {
	row, err := r.q.GetScheduleByRoomID(ctx, roomID)
	if err != nil {
		return domain.Schedule{}, err
	}
	return scheduleFromRow(row), nil
}
