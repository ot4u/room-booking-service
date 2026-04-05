package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/avito-internships/test-backend-1-ot4u/internal/database/sqlc"
	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

func (r *Repository) CreateBooking(ctx context.Context, b domain.Booking) (domain.Booking, error) {
	var link pgtype.Text
	if b.ConferenceLink != nil {
		link = pgtype.Text{String: *b.ConferenceLink, Valid: true}
	}
	row, err := r.q.CreateBooking(ctx, sqlc.CreateBookingParams{
		ID:             b.ID,
		SlotID:         b.SlotID,
		UserID:         b.UserID,
		ConferenceLink: link,
	})
	if err != nil {
		return domain.Booking{}, err
	}
	return bookingFromRow(row), nil
}

func (r *Repository) UpdateBookingConferenceLink(ctx context.Context, id uuid.UUID, link string) (domain.Booking, error) {
	row, err := r.q.UpdateBookingConferenceLink(ctx, sqlc.UpdateBookingConferenceLinkParams{
		ID:             id,
		ConferenceLink: pgtype.Text{String: link, Valid: true},
	})
	if err != nil {
		return domain.Booking{}, err
	}
	return bookingFromRow(row), nil
}

func (r *Repository) GetBookingByID(ctx context.Context, id uuid.UUID) (domain.Booking, error) {
	row, err := r.q.GetBookingByID(ctx, id)
	if err != nil {
		return domain.Booking{}, err
	}
	return bookingFromRow(row), nil
}

func (r *Repository) GetBookingByIDForUpdate(ctx context.Context, id uuid.UUID) (domain.Booking, error) {
	row, err := r.q.GetBookingByIDForUpdate(ctx, id)
	if err != nil {
		return domain.Booking{}, err
	}
	return bookingFromRow(row), nil
}

func (r *Repository) CancelBooking(ctx context.Context, id uuid.UUID) (domain.Booking, error) {
	row, err := r.q.CancelBooking(ctx, id)
	if err != nil {
		return domain.Booking{}, err
	}
	return bookingFromRow(row), nil
}

func (r *Repository) ListBookingsPaginated(ctx context.Context, limit, offset int32) ([]domain.Booking, error) {
	rows, err := r.q.ListBookingsPaginated(ctx, sqlc.ListBookingsPaginatedParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Booking, 0, len(rows))
	for _, row := range rows {
		out = append(out, bookingFromRow(row))
	}
	return out, nil
}

func (r *Repository) CountBookings(ctx context.Context) (int64, error) {
	return r.q.CountBookings(ctx)
}

func (r *Repository) ListUserFutureBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error) {
	rows, err := r.q.ListUserFutureBookings(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Booking, 0, len(rows))
	for _, row := range rows {
		out = append(out, bookingFromRow(row))
	}
	return out, nil
}
