package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
	"github.com/avito-internships/test-backend-1-ot4u/internal/middleware"
)

// GetRoomsList godoc
//
//	@Summary		List rooms
//	@Description	Returns all meeting rooms available to admin and user roles.
//	@Tags			Rooms
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	RoomsEnvelope
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/rooms/list [get]
//
// GetRoomsList возвращает список переговорок (требуется JWT).
func (s *Server) GetRoomsList(c echo.Context) error {
	if _, ok := middleware.Claims(c); !ok {
		return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: ErrorBody{Code: "UNAUTHORIZED", Message: "unauthorized"}})
	}

	rooms, err := s.rooms.ListRooms(c.Request().Context())
	if err != nil {
		code, payload := mapServiceError(err)
		return c.JSON(code, payload)
	}
	out := make([]RoomResponse, 0, len(rooms))
	for _, r := range rooms {
		out = append(out, toRoom(r))
	}
	return c.JSON(http.StatusOK, RoomsEnvelope{Rooms: out})
}

// PostRoomsCreate godoc
//
//	@Summary		Create room
//	@Description	Creates a meeting room. Only admin can call this endpoint.
//	@Tags			Rooms
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		RoomsCreateJSONRequestBody	true	"Room payload"
//	@Success		201		{object}	RoomEnvelope
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		403		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/rooms/create [post]
//
// PostRoomsCreate создаёт переговорку (только admin).
func (s *Server) PostRoomsCreate(c echo.Context) error {
	cl, ok := middleware.Claims(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: ErrorBody{Code: "UNAUTHORIZED", Message: "unauthorized"}})
	}
	if cl.Role != domain.RoleAdmin {
		return c.JSON(http.StatusForbidden, ErrorResponse{Error: ErrorBody{Code: "FORBIDDEN", Message: "admin only"}})
	}
	var body RoomsCreateJSONRequestBody
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "invalid body"}})
	}
	room, err := s.rooms.CreateRoom(c.Request().Context(), body.Name, body.Description, body.Capacity)
	if err != nil {
		code, payload := mapServiceError(err)
		return c.JSON(code, payload)
	}
	return c.JSON(http.StatusCreated, RoomEnvelope{Room: toRoom(room)})
}
