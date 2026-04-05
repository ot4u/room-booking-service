package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	contract "github.com/avito-internships/test-backend-1-ot4u/api"
	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
	"github.com/avito-internships/test-backend-1-ot4u/internal/middleware"
)

// PostBookingsCreate godoc
//
//	@Summary		Create booking
//	@Description	Creates a booking for the current user. Only user role is allowed.
//	@Tags			Bookings
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		BookingsCreateJSONRequestBody	true	"Booking payload"
//	@Success		201		{object}	BookingEnvelope
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		403		{object}	ErrorResponse
//	@Failure		404		{object}	ErrorResponse
//	@Failure		409		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/bookings/create [post]
//
// PostBookingsCreate создаёт бронь (только user; userId из JWT).
func (s *Server) PostBookingsCreate(c echo.Context) error {
	cl, ok := middleware.Claims(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: ErrorBody{Code: "UNAUTHORIZED", Message: "unauthorized"}})
	}
	if cl.Role != domain.RoleUser {
		return c.JSON(http.StatusForbidden, ErrorResponse{Error: ErrorBody{Code: "FORBIDDEN", Message: "user role required"}})
	}
	var body BookingsCreateJSONRequestBody
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "invalid body"}})
	}
	slotID, err := uuid.Parse(body.SlotID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "invalid slot id"}})
	}
	want := false
	if body.CreateConferenceLink != nil {
		want = *body.CreateConferenceLink
	}
	b, err := s.bookings.CreateBooking(c.Request().Context(), cl.UserID, cl.Role, slotID, want)
	if err != nil {
		code, payload := mapServiceError(err)
		return c.JSON(code, payload)
	}
	return c.JSON(http.StatusCreated, BookingEnvelope{Booking: toBooking(b)})
}

// GetBookingsList godoc
//
//	@Summary		List all bookings
//	@Description	Returns paginated bookings list. Only admin role is allowed.
//	@Tags			Bookings
//	@Produce		json
//	@Security		BearerAuth
//	@Param			page		query		int	false	"Page number"
//	@Param			pageSize	query		int	false	"Page size"
//	@Success		200			{object}	BookingsListEnvelope
//	@Failure		400			{object}	ErrorResponse
//	@Failure		401			{object}	ErrorResponse
//	@Failure		403			{object}	ErrorResponse
//	@Failure		500			{object}	ErrorResponse
//	@Router			/bookings/list [get]
//
// GetBookingsList — все брони с пагинацией (только admin).
func (s *Server) GetBookingsList(c echo.Context, params contract.GetBookingsListParams) error {
	cl, ok := middleware.Claims(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: ErrorBody{Code: "UNAUTHORIZED", Message: "unauthorized"}})
	}
	if cl.Role != domain.RoleAdmin {
		return c.JSON(http.StatusForbidden, ErrorResponse{Error: ErrorBody{Code: "FORBIDDEN", Message: "admin only"}})
	}
	page := 1
	pageSize := 20
	if params.Page != nil {
		page = *params.Page
	}
	if params.PageSize != nil {
		pageSize = *params.PageSize
	}
	rows, pag, err := s.bookings.ListBookingsAdmin(c.Request().Context(), page, pageSize)
	if err != nil {
		code, payload := mapServiceError(err)
		return c.JSON(code, payload)
	}
	out := make([]BookingResponse, 0, len(rows))
	for _, b := range rows {
		out = append(out, toBooking(b))
	}
	return c.JSON(http.StatusOK, BookingsListEnvelope{
		Bookings:   out,
		Pagination: PaginationResponse{Page: pag.Page, PageSize: pag.PageSize, Total: pag.Total},
	})
}

// GetBookingsMy godoc
//
//	@Summary		List my bookings
//	@Description	Returns future bookings of the current user.
//	@Tags			Bookings
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	BookingsEnvelope
//	@Failure		401	{object}	ErrorResponse
//	@Failure		403	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/bookings/my [get]
//
// GetBookingsMy — брони текущего пользователя на будущее (только user).
func (s *Server) GetBookingsMy(c echo.Context) error {
	cl, ok := middleware.Claims(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: ErrorBody{Code: "UNAUTHORIZED", Message: "unauthorized"}})
	}
	if cl.Role != domain.RoleUser {
		return c.JSON(http.StatusForbidden, ErrorResponse{Error: ErrorBody{Code: "FORBIDDEN", Message: "user role required"}})
	}
	rows, err := s.bookings.ListMyBookings(c.Request().Context(), cl.UserID, cl.Role)
	if err != nil {
		code, payload := mapServiceError(err)
		return c.JSON(code, payload)
	}
	out := make([]BookingResponse, 0, len(rows))
	for _, b := range rows {
		out = append(out, toBooking(b))
	}
	return c.JSON(http.StatusOK, BookingsEnvelope{Bookings: out})
}

// PostBookingsBookingIdCancel godoc
//
//	@Summary		Cancel booking
//	@Description	Cancels the current user's booking. The operation is idempotent.
//	@Tags			Bookings
//	@Produce		json
//	@Security		BearerAuth
//	@Param			bookingId	path		string	true	"Booking ID"
//	@Success		200			{object}	BookingEnvelope
//	@Failure		401			{object}	ErrorResponse
//	@Failure		403			{object}	ErrorResponse
//	@Failure		404			{object}	ErrorResponse
//	@Failure		500			{object}	ErrorResponse
//	@Router			/bookings/{bookingId}/cancel [post]
//
// PostBookingsBookingIdCancel отменяет свою бронь (идемпотентно).
func (s *Server) PostBookingsBookingIdCancel(c echo.Context, bookingID contract.BookingIdPath) error {
	cl, ok := middleware.Claims(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: ErrorBody{Code: "UNAUTHORIZED", Message: "unauthorized"}})
	}
	if cl.Role != domain.RoleUser {
		return c.JSON(http.StatusForbidden, ErrorResponse{Error: ErrorBody{Code: "FORBIDDEN", Message: "user role required"}})
	}
	b, err := s.bookings.CancelBooking(c.Request().Context(), cl.UserID, cl.Role, bookingID)
	if err != nil {
		code, payload := mapServiceError(err)
		return c.JSON(code, payload)
	}
	return c.JSON(http.StatusOK, BookingEnvelope{Booking: toBooking(b)})
}
