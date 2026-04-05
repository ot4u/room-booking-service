package service

import (
	"context"
	"math"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

// ListRooms возвращает список переговорок (для admin и user).
func (s *Service) ListRooms(ctx context.Context) ([]domain.Room, error) {
	return s.rooms.ListRooms(ctx)
}

// CreateRoom создаёт переговорку (ожидается вызов только для роли admin на уровне HTTP).
func (s *Service) CreateRoom(ctx context.Context, name string, description *string, capacity *int) (domain.Room, error) {
	if name == "" {
		return domain.Room{}, ErrInvalidInput
	}
	if capacity != nil && (*capacity < math.MinInt32 || *capacity > math.MaxInt32) {
		return domain.Room{}, ErrInvalidInput
	}
	r := domain.Room{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
	}
	return s.rooms.CreateRoom(ctx, r)
}
