package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avito-internships/test-backend-1-ot4u/internal/service"
)

type TxManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

func (m *TxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context, repos service.TxRepositories) error) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			err = rollbackErr
		}
	}()

	repo := New(tx)
	if err := fn(ctx, txRepositories{repo: repo}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type txRepositories struct {
	repo *Repository
}

func (r txRepositories) Users() service.UserRepository {
	return r.repo
}

func (r txRepositories) Rooms() service.RoomRepository {
	return r.repo
}

func (r txRepositories) Schedules() service.ScheduleRepository {
	return r.repo
}

func (r txRepositories) Slots() service.SlotRepository {
	return r.repo
}

func (r txRepositories) Bookings() service.BookingRepository {
	return r.repo
}

func (r txRepositories) Sessions() service.SessionRepository {
	return r.repo
}
