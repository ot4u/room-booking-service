package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

// ListAvailableSlots возвращает свободные слоты на дату: комната должна существовать; без расписания — пустой список.
func (s *Service) ListAvailableSlots(ctx context.Context, roomID uuid.UUID, dateUTC time.Time) ([]domain.Slot, error) {
	if _, err := s.rooms.GetRoomByID(ctx, roomID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}
	if _, err := s.schedules.GetScheduleByRoomID(ctx, roomID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []domain.Slot{}, nil
		}
		return nil, err
	}
	return s.slots.ListSlotsByRoomAndDate(ctx, roomID, dateUTC)
}
