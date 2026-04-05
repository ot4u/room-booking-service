// Генерация слотов по расписанию (длина слота 30 минут, время UTC).
package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

const slotDuration = 30 * time.Minute

// apiWeekday переводит день Go (воскресенье=0) в формат API: 1=Пн … 7=Вс.
func apiWeekday(t time.Time) int {
	if t.Weekday() == time.Sunday {
		return 7
	}
	return int(t.Weekday())
}

// dayIncluded проверяет, входит ли день недели (в формате API) в список дней расписания.
func dayIncluded(days []int, weekday int) bool {
	for _, d := range days {
		if d == weekday {
			return true
		}
	}
	return false
}

// GenerateSlots строит список слотов для комнаты на каждый день в диапазоне [fromUTC, toUTC] по дням недели и часам.
func GenerateSlots(
	roomID uuid.UUID,
	days []int,
	startClock, endClock time.Duration,
	fromUTC, toUTC time.Time,
) ([]domain.Slot, error) {
	if startClock >= endClock {
		return nil, fmt.Errorf("start must be before end")
	}
	fromDay := time.Date(fromUTC.Year(), fromUTC.Month(), fromUTC.Day(), 0, 0, 0, 0, time.UTC)
	toDay := time.Date(toUTC.Year(), toUTC.Month(), toUTC.Day(), 0, 0, 0, 0, time.UTC)

	var out []domain.Slot
	for day := fromDay; !day.After(toDay); day = day.AddDate(0, 0, 1) {
		if !dayIncluded(days, apiWeekday(day)) {
			continue
		}
		lastEnd := day.Add(endClock)
		for cursor := day.Add(startClock); !cursor.Add(slotDuration).After(lastEnd); cursor = cursor.Add(slotDuration) {
			start := cursor
			end := cursor.Add(slotDuration)
			out = append(out, domain.Slot{
				ID:     uuid.New(),
				RoomID: roomID,
				Start:  start,
				End:    end,
			})
		}
	}
	return out, nil
}

// parseClock разбирает строку "HH:MM" (UTC-логика дня) в длительность от полуночи.
func parseClock(s string) (time.Duration, error) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, err
	}
	h, m, sec := t.Clock()
	if sec != 0 {
		return 0, fmt.Errorf("seconds not allowed")
	}
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute, nil
}
