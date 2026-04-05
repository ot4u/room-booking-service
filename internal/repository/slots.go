package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/avito-internships/test-backend-1-ot4u/internal/database/sqlc"
	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

func (r *Repository) BulkCreateSlots(
	ctx context.Context,
	ids []uuid.UUID,
	roomID uuid.UUID,
	starts []time.Time,
	ends []time.Time,
) error {
	if len(ids) == 0 {
		return nil
	}
	roomIDs := make([]uuid.UUID, len(ids))
	s3 := make([]pgtype.Timestamptz, len(ids))
	s4 := make([]pgtype.Timestamptz, len(ids))
	for i := range ids {
		roomIDs[i] = roomID
		s3[i] = pgtype.Timestamptz{Time: starts[i].UTC(), Valid: true}
		s4[i] = pgtype.Timestamptz{Time: ends[i].UTC(), Valid: true}
	}
	return r.q.BulkCreateSlots(ctx, sqlc.BulkCreateSlotsParams{
		Column1: ids,
		Column2: roomIDs,
		Column3: s3,
		Column4: s4,
	})
}

func (r *Repository) ListSlotsByRoomAndDate(ctx context.Context, roomID uuid.UUID, dayUTC time.Time) ([]domain.Slot, error) {
	dayStart := time.Date(dayUTC.Year(), dayUTC.Month(), dayUTC.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)
	rows, err := r.q.ListSlotsByRoomAndDate(ctx, sqlc.ListSlotsByRoomAndDateParams{
		RoomID:      roomID,
		StartTime:   pgtype.Timestamp{Time: dayStart, Valid: true},
		StartTime_2: pgtype.Timestamp{Time: dayEnd, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Slot, 0, len(rows))
	for _, row := range rows {
		out = append(out, slotFromRow(row))
	}
	return out, nil
}

func (r *Repository) GetSlotByID(ctx context.Context, id uuid.UUID) (domain.Slot, error) {
	row, err := r.q.GetSlotByID(ctx, id)
	if err != nil {
		return domain.Slot{}, err
	}
	return slotFromRow(row), nil
}

func (r *Repository) GetSlotByIDForUpdate(ctx context.Context, id uuid.UUID) (domain.Slot, error) {
	row, err := r.q.GetSlotByIDForUpdate(ctx, id)
	if err != nil {
		return domain.Slot{}, err
	}
	return slotFromRow(row), nil
}

func (r *Repository) HasActiveBookingForSlot(ctx context.Context, slotID uuid.UUID) (bool, error) {
	return r.q.HasActiveBookingForSlot(ctx, slotID)
}
