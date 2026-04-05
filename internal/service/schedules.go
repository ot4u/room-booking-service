package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

// ValidateScheduleDays проверяет, что дни недели в диапазоне 1–7 и список не пуст.
func ValidateScheduleDays(days []int) error {
	if len(days) == 0 {
		return ErrInvalidInput
	}
	for _, d := range days {
		if d < 1 || d > 7 {
			return ErrInvalidInput
		}
	}
	return nil
}

// durationToPgTime переводит длительность от полуночи в pgtype.Time для записи в колонку TIME.
func durationToPgTime(d time.Duration) pgtype.Time {
	return pgtype.Time{Microseconds: d.Microseconds(), Valid: true}
}

// CreateSchedule создаёт расписание и в той же транзакции генерирует слоты на окно SLOT_GENERATION_DAYS.
func (s *Service) CreateSchedule(ctx context.Context, roomID uuid.UUID, days []int, startStr, endStr string) (domain.Schedule, error) {
	if err := ValidateScheduleDays(days); err != nil {
		return domain.Schedule{}, err
	}
	startDur, err := parseClock(startStr)
	if err != nil {
		return domain.Schedule{}, ErrInvalidInput
	}
	endDur, err := parseClock(endStr)
	if err != nil {
		return domain.Schedule{}, ErrInvalidInput
	}
	if startDur >= endDur {
		return domain.Schedule{}, ErrInvalidInput
	}

	now := time.Now().UTC()
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, s.cfg.SlotGenerationDays)

	slots, err := GenerateSlots(roomID, days, startDur, endDur, from, to)
	if err != nil {
		return domain.Schedule{}, err
	}

	var created domain.Schedule
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context, repos TxRepositories) error {
		if _, err := repos.Rooms().GetRoomByID(ctx, roomID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrRoomNotFound
			}
			return err
		}

		if _, err := repos.Schedules().GetScheduleByRoomID(ctx, roomID); err == nil {
			return ErrScheduleExists
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		sch := domain.Schedule{
			ID:         uuid.New(),
			RoomID:     roomID,
			DaysOfWeek: days,
			StartTime:  startStr,
			EndTime:    endStr,
		}

		created, err = repos.Schedules().CreateSchedule(ctx, sch, durationToPgTime(startDur), durationToPgTime(endDur))
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return ErrScheduleExists
			}
			return err
		}

		if len(slots) == 0 {
			return nil
		}
		ids := make([]uuid.UUID, len(slots))
		starts := make([]time.Time, len(slots))
		ends := make([]time.Time, len(slots))
		for i := range slots {
			ids[i] = slots[i].ID
			starts[i] = slots[i].Start
			ends[i] = slots[i].End
		}
		return repos.Slots().BulkCreateSlots(ctx, ids, roomID, starts, ends)
	})
	if err != nil {
		return domain.Schedule{}, err
	}
	return created, nil
}
