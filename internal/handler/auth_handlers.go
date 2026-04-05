package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/avito-internships/test-backend-1-ot4u/internal/domain"
)

// PostRegister godoc
//
//	@Summary		Register user
//	@Description	Creates a new user account with email, password and role.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		RegisterJSONRequestBody	true	"Registration payload"
//	@Success		201		{object}	UserEnvelope
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/register [post]
//
// PostRegister обрабатывает регистрацию пользователя (email, пароль, роль).
func (s *Server) PostRegister(c echo.Context) error {
	var body RegisterJSONRequestBody
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "invalid body"}})
	}
	role := domain.Role(body.Role)
	u, err := s.auth.Register(c.Request().Context(), body.Email, body.Password, role)
	if err != nil {
		code, payload := mapServiceError(err)
		return c.JSON(code, payload)
	}
	return c.JSON(http.StatusCreated, UserEnvelope{User: toUser(u)})
}

// PostLogin godoc
//
//	@Summary		Login with email and password
//	@Description	Authenticates a user and returns a JWT token.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		LoginJSONRequestBody	true	"Login payload"
//	@Success		200		{object}	TokenResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/login [post]
//
// PostLogin — вход по email/паролю, ответ с JWT.
func (s *Server) PostLogin(c echo.Context) error {
	var body LoginJSONRequestBody
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "invalid body"}})
	}
	tok, err := s.auth.Login(c.Request().Context(), body.Email, body.Password)
	if err != nil {
		code, payload := mapServiceError(err)
		return c.JSON(code, payload)
	}
	return c.JSON(http.StatusOK, TokenResponse{Token: tok})
}

// PostDummyLogin godoc
//
//	@Summary		Get dummy JWT by role
//	@Description	Returns a stable JWT token for either admin or user role for testing scenarios.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		DummyLoginJSONRequestBody	true	"Dummy login payload"
//	@Success		200		{object}	TokenResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/dummyLogin [post]
//
// PostDummyLogin выдаёт тестовый JWT по роли (фиксированные UUID пользователей).
func (s *Server) PostDummyLogin(c echo.Context) error {
	var body DummyLoginJSONRequestBody
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Error: ErrorBody{Code: "INVALID_REQUEST", Message: "invalid body"}})
	}
	tok, err := s.auth.DummyLogin(c.Request().Context(), domain.Role(body.Role))
	if err != nil {
		code, payload := mapServiceError(err)
		return c.JSON(code, payload)
	}
	return c.JSON(http.StatusOK, TokenResponse{Token: tok})
}
