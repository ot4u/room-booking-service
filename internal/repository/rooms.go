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

func (r *Repository) CreateRoom(ctx context.Context, room domain.Room) (domain.Room, error) {
	var desc pgtype.Text
	if room.Description != nil {
		desc = pgtype.Text{String: *room.Description, Valid: true}
	}
	var cap pgtype.Int4
	if room.Capacity != nil {
		if *room.Capacity < math.MinInt32 || *room.Capacity > math.MaxInt32 {
			return domain.Room{}, fmt.Errorf("room capacity out of int32 range")
		}
		cap = pgtype.Int4{Int32: int32(*room.Capacity), Valid: true}
	}
	row, err := r.q.CreateRoom(ctx, sqlc.CreateRoomParams{
		ID:          room.ID,
		Name:        room.Name,
		Description: desc,
		Capacity:    cap,
	})
	if err != nil {
		return domain.Room{}, err
	}
	return roomFromRow(row), nil
}

func (r *Repository) GetRoomByID(ctx context.Context, id uuid.UUID) (domain.Room, error) {
	row, err := r.q.GetRoomByID(ctx, id)
	if err != nil {
		return domain.Room{}, err
	}
	return roomFromRow(row), nil
}

func (r *Repository) ListRooms(ctx context.Context) ([]domain.Room, error) {
	rows, err := r.q.ListRooms(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Room, 0, len(rows))
	for _, row := range rows {
		out = append(out, roomFromRow(row))
	}
	return out, nil
}
