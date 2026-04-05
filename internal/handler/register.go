package handler

import (
	"github.com/labstack/echo/v4"

	contract "github.com/avito-internships/test-backend-1-ot4u/api"
)

// RegisterHandlers wires service routes and project-specific helper endpoints.
func RegisterHandlers(e *echo.Echo, si *Server) {
	e.GET("/_info", si.GetInfo)
	e.GET("/swagger", si.GetSwaggerUI)
	e.GET("/swagger/", si.GetSwaggerUI)
	e.GET("/swagger/index.html", si.GetSwaggerUI)
	e.GET("/swagger.json", si.GetSwaggerJSON)
	e.GET("/swagger.yaml", si.GetSwaggerYAML)
	contract.RegisterHandlers(e, si)
}
