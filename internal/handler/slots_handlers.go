package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	contract "github.com/avito-internships/test-backend-1-ot4u/api"
	"github.com/avito-internships/test-backend-1-ot4u/internal/middleware"
)

// GetRoomsRoomIdSlotsList godoc
//
//	@Summary		List available room slots
//	@Description	Returns free booking slots for a room on the requested UTC date.
//	@Tags			Slots
//	@Produce		json
//	@Security		BearerAuth
//	@Param			roomId	path		string	true	"Room ID"
//	@Param			date	query		string	true	"UTC date in format YYYY-MM-DD"
//	@Success		200		{object}	SlotsEnvelope
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		404		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/rooms/{roomId}/slots/list [get]
//
// GetRoomsRoomIdSlotsList возвращает список свободных слотов на дату.
func (s *Server) GetRoomsRoomIdSlotsList(c echo.Context, roomID contract.RoomIdPath, params contract.GetRoomsRoomIdSlotsListParams) error {
	if _, ok := middleware.Claims(c); !ok {
		return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: ErrorBody{Code: "UNAUTHORIZED", Message: "unauthorized"}})
	}
	if params.Date.Time.IsZero() {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "date is required"}})
	}
	slots, err := s.slots.ListAvailableSlots(c.Request().Context(), roomID, params.Date.Time)
	if err != nil {
		code, payload := mapServiceError(err)
		return c.JSON(code, payload)
	}
	out := make([]SlotResponse, 0, len(slots))
	for _, sl := range slots {
		out = append(out, toSlot(sl))
	}
	return c.JSON(http.StatusOK, SlotsEnvelope{Slots: out})
}
