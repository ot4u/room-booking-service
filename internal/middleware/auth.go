package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/avito-internships/test-backend-1-ot4u/internal/auth"
)

const BearerPrefix = "Bearer "

const userClaimsCtxKey = "user_claims"

func AuthSkipper(c echo.Context) bool {
	p := c.Request().URL.Path
	if strings.HasPrefix(p, "/swagger") {
		return true
	}
	switch p {
	case "/_info", "/register", "/login", "/dummyLogin":
		return true
	default:
		return false
	}
}

type SessionChecker interface {
	HasSession(ctx context.Context, userID uuid.UUID, token string) (bool, error)
}

func JWTAuth(j *auth.JWT, sessions SessionChecker) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if AuthSkipper(c) {
				return next(c)
			}
			h := c.Request().Header.Get(echo.HeaderAuthorization)
			if h == "" || !strings.HasPrefix(h, BearerPrefix) {
				return c.JSON(http.StatusUnauthorized, ErrorPayload("UNAUTHORIZED", "missing bearer token"))
			}
			raw := strings.TrimPrefix(h, BearerPrefix)
			claims, err := j.Parse(raw)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, ErrorPayload("UNAUTHORIZED", "invalid token"))
			}
			ok, err := sessions.HasSession(c.Request().Context(), claims.UserID, raw)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, ErrorPayload("UNAUTHORIZED", "invalid token"))
			}
			if !ok {
				return c.JSON(http.StatusUnauthorized, ErrorPayload("UNAUTHORIZED", "invalid token"))
			}
			c.Set(userClaimsCtxKey, claims)
			return next(c)
		}
	}
}

func ErrorPayload(code, msg string) map[string]any {
	return map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	}
}

func Claims(c echo.Context) (*auth.Claims, bool) {
	v := c.Get(userClaimsCtxKey)
	if v == nil {
		return nil, false
	}
	cl, ok := v.(*auth.Claims)
	return cl, ok
}
