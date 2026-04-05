// Пакет service объявляет доменные ошибки, которые мапятся в HTTP в handler.
package service

import "errors"

// Общие ошибки сервисного слоя.
var (
	ErrNotFound       = errors.New("entity not found")
	ErrInvalidInput   = errors.New("invalid input")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrInternalServer = errors.New("internal server error")
)

// Ошибки аутентификации
var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidToken       = errors.New("invalid token")
	ErrExpiredToken       = errors.New("token has expired")
)

// Ошибки бронирования
var (
	ErrSlotAlreadyBooked  = errors.New("slot is already booked")
	ErrPastSlot           = errors.New("cannot book past slot")
	ErrBookingNotFound    = errors.New("booking not found")
	ErrCannotCancelOthers = errors.New("cannot cancel another user's booking")
)

// Ошибки комнат и расписания
var (
	ErrRoomNotFound   = errors.New("room not found")
	ErrScheduleExists = errors.New("schedule for this room already exists")
	ErrSlotNotFound   = errors.New("slot not found")
)

// Ошибки пользователей
var (
	ErrUserNotFound = errors.New("user not found")
)
