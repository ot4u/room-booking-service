package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	contract "github.com/avito-internships/test-backend-1-ot4u/api"
	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
	"github.com/avito-internships/test-backend-1-ot4u/internal/middleware"
)

// PostRoomsRoomIdScheduleCreate godoc
//
//	@Summary		Create room schedule
//	@Description	Creates a room schedule once and generates 30-minute booking slots.
//	@Tags			Schedules
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			roomId	path		string									true	"Room ID"
//	@Param			request	body		RoomsRoomIDScheduleCreateJSONRequestBody	true	"Schedule payload"
//	@Success		201		{object}	ScheduleEnvelope
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		403		{object}	ErrorResponse
//	@Failure		404		{object}	ErrorResponse
//	@Failure		409		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/rooms/{roomId}/schedule/create [post]
//
// PostRoomsRoomIdScheduleCreate создаёт расписание для комнаты один раз (только admin).
func (s *Server) PostRoomsRoomIdScheduleCreate(c echo.Context, roomID contract.RoomIdPath) error {
	cl, ok := middleware.Claims(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: ErrorBody{Code: "UNAUTHORIZED", Message: "unauthorized"}})
	}
	if cl.Role != domain.RoleAdmin {
		return c.JSON(http.StatusForbidden, ErrorResponse{Error: ErrorBody{Code: "FORBIDDEN", Message: "admin only"}})
	}
	var body RoomsRoomIDScheduleCreateJSONRequestBody
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "invalid body"}})
	}
	if body.RoomID != "" {
		if body.RoomID != roomID.String() {
			return c.JSON(http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "roomId mismatch"}})
		}
	}
	sch, err := s.schedules.CreateSchedule(c.Request().Context(), roomID, body.DaysOfWeek, body.StartTime, body.EndTime)
	if err != nil {
		code, payload := mapServiceError(err)
		return c.JSON(code, payload)
	}
	return c.JSON(http.StatusCreated, ScheduleEnvelope{Schedule: toSchedule(sch)})
}
