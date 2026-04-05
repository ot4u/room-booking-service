package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

// ValidatePagination проверяет параметры пагинации для списка броней (admin).
func ValidatePagination(page, pageSize int) error {
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return ErrInvalidInput
	}
	return nil
}

// CreateBooking создаёт активную бронь в транзакции; роль должна быть user; при необходимости запрашивает ссылку на конференцию.
func (s *Service) CreateBooking(ctx context.Context, userID uuid.UUID, role domain.Role, slotID uuid.UUID, wantConference bool) (domain.Booking, error) {
	if role != domain.RoleUser {
		return domain.Booking{}, ErrForbidden
	}

	var out domain.Booking
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context, repos TxRepositories) error {
		slot, err := repos.Slots().GetSlotByIDForUpdate(ctx, slotID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrSlotNotFound
			}
			return err
		}

		now := time.Now().UTC()
		if slot.Start.Before(now) {
			return ErrPastSlot
		}

		taken, err := repos.Slots().HasActiveBookingForSlot(ctx, slotID)
		if err != nil {
			return err
		}
		if taken {
			return ErrSlotAlreadyBooked
		}

		bookingID := uuid.New()
		var link *string
		if wantConference {
			l, err := s.confSvc.CreateConferenceLink(ctx, bookingID)
			if err != nil {
				return fmt.Errorf("conference service: %w", err)
			}
			link = &l
		}

		b := domain.Booking{
			ID:             bookingID,
			SlotID:         slotID,
			UserID:         userID,
			Status:         domain.BookingActive,
			ConferenceLink: link,
		}
		out, err = repos.Bookings().CreateBooking(ctx, b)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return ErrSlotAlreadyBooked
			}
			return err
		}
		return nil
	})
	if err != nil {
		return domain.Booking{}, err
	}
	return out, nil
}

// ListBookingsAdmin возвращает все брони с пагинацией (только для admin на уровне HTTP).
func (s *Service) ListBookingsAdmin(ctx context.Context, page, pageSize int) ([]domain.Booking, domain.Pagination, error) {
	if err := ValidatePagination(page, pageSize); err != nil {
		return nil, domain.Pagination{}, err
	}
	total, err := s.bookings.CountBookings(ctx)
	if err != nil {
		return nil, domain.Pagination{}, err
	}
	offset, err := safeInt32((page - 1) * pageSize)
	if err != nil {
		return nil, domain.Pagination{}, ErrInvalidInput
	}
	limit, err := safeInt32(pageSize)
	if err != nil {
		return nil, domain.Pagination{}, ErrInvalidInput
	}
	rows, err := s.bookings.ListBookingsPaginated(ctx, limit, offset)
	if err != nil {
		return nil, domain.Pagination{}, err
	}
	return rows, domain.Pagination{Page: page, PageSize: pageSize, Total: total}, nil
}

// ListMyBookings — брони текущего пользователя на будущие слоты (только user).
func (s *Service) ListMyBookings(ctx context.Context, userID uuid.UUID, role domain.Role) ([]domain.Booking, error) {
	if role != domain.RoleUser {
		return nil, ErrForbidden
	}
	return s.bookings.ListUserFutureBookings(ctx, userID)
}

// CancelBooking отменяет бронь в транзакции; идемпотентно для уже отменённой.
func (s *Service) CancelBooking(ctx context.Context, userID uuid.UUID, role domain.Role, bookingID uuid.UUID) (domain.Booking, error) {
	if role != domain.RoleUser {
		return domain.Booking{}, ErrForbidden
	}

	var out domain.Booking
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context, repos TxRepositories) error {
		b, err := repos.Bookings().GetBookingByIDForUpdate(ctx, bookingID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrBookingNotFound
			}
			return err
		}
		if b.UserID != userID {
			return ErrCannotCancelOthers
		}

		out, err = repos.Bookings().CancelBooking(ctx, bookingID)
		return err
	})
	if err != nil {
		return domain.Booking{}, err
	}
	return out, nil
}

func safeInt32(v int) (int32, error) {
	if v < math.MinInt32 || v > math.MaxInt32 {
		return 0, ErrInvalidInput
	}
	return int32(v), nil
}
