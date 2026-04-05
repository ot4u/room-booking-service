package handler

import (
	"errors"
	"net/http"

	"github.com/avito-internships/test-backend-1-ot4u/internal/service"
)

// mapServiceError сопоставляет доменные/сервисные ошибки с HTTP-кодом и телом ErrorResponse из api.yaml.
func mapServiceError(err error) (int, ErrorResponse) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		return http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "invalid request"}}
	case errors.Is(err, service.ErrUnauthorized):
		return http.StatusUnauthorized, ErrorResponse{Error: ErrorBody{Code: "UNAUTHORIZED", Message: "unauthorized"}}
	case errors.Is(err, service.ErrForbidden):
		return http.StatusForbidden, ErrorResponse{Error: ErrorBody{Code: "FORBIDDEN", Message: "forbidden"}}
	case errors.Is(err, service.ErrRoomNotFound):
		return http.StatusNotFound, ErrorResponse{Error: ErrorBody{Code: "ROOM_NOT_FOUND", Message: "room not found"}}
	case errors.Is(err, service.ErrSlotNotFound):
		return http.StatusNotFound, ErrorResponse{Error: ErrorBody{Code: "SLOT_NOT_FOUND", Message: "slot not found"}}
	case errors.Is(err, service.ErrBookingNotFound):
		return http.StatusNotFound, ErrorResponse{Error: ErrorBody{Code: "BOOKING_NOT_FOUND", Message: "booking not found"}}
	case errors.Is(err, service.ErrScheduleExists):
		return http.StatusConflict, ErrorResponse{Error: ErrorBody{Code: "SCHEDULE_EXISTS", Message: "schedule already exists"}}
	case errors.Is(err, service.ErrSlotAlreadyBooked):
		return http.StatusConflict, ErrorResponse{Error: ErrorBody{Code: "SLOT_ALREADY_BOOKED", Message: "slot already booked"}}
	case errors.Is(err, service.ErrEmailAlreadyExists):
		return http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "invalid request"}}
	case errors.Is(err, service.ErrInvalidCredentials):
		return http.StatusUnauthorized, ErrorResponse{Error: ErrorBody{Code: "UNAUTHORIZED", Message: "unauthorized"}}
	case errors.Is(err, service.ErrCannotCancelOthers):
		return http.StatusForbidden, ErrorResponse{Error: ErrorBody{Code: "FORBIDDEN", Message: "forbidden"}}
	case errors.Is(err, service.ErrPastSlot):
		return http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "invalid request"}}
	default:
		return http.StatusInternalServerError, ErrorResponse{Error: ErrorBody{Code: "INTERNAL_ERROR", Message: "internal server error"}}
	}
}
