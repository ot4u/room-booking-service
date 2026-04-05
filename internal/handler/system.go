package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

const swaggerUIHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Room Booking API Docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
  <style>
    html { box-sizing: border-box; overflow-y: scroll; }
    *, *:before, *:after { box-sizing: inherit; }
    body { margin: 0; background: #f4f7fb; }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js" crossorigin></script>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-standalone-preset.js" crossorigin></script>
  <script>
    window.onload = function() {
      window.ui = SwaggerUIBundle({
        url: "/swagger.json",
        dom_id: "#swagger-ui",
        deepLinking: true,
        presets: [
          SwaggerUIBundle.presets.apis,
          SwaggerUIStandalonePreset
        ],
        layout: "StandaloneLayout"
      });
    };
  </script>
</body>
</html>
`

// GetInfo godoc
//
//	@Summary		Service healthcheck
//	@Description	Returns 200 OK for any request to confirm the service is alive.
//	@Tags			System
//	@Success		200
//	@Router			/_info [get]
//
// GetInfo — служебный эндпоинт проверки живости (всегда 200 без тела).
func (s *Server) GetInfo(c echo.Context) error {
	return c.NoContent(http.StatusOK)
}

// GetSwaggerUI godoc
//
//	@Summary		Swagger UI
//	@Description	Returns interactive Swagger UI for the generated OpenAPI specification.
//	@Tags			System
//	@Produce		html
//	@Success		200	{string}	string
//	@Router			/swagger [get]
//
// GetSwaggerUI отдаёт Swagger UI для просмотра и тестирования API.
func (s *Server) GetSwaggerUI(c echo.Context) error {
	return c.HTML(http.StatusOK, swaggerUIHTML)
}

// GetSwaggerJSON godoc
//
//	@Summary		Generated Swagger JSON
//	@Description	Returns generated OpenAPI documentation in JSON format.
//	@Tags			System
//	@Produce		json
//	@Success		200	{object}	map[string]any
//	@Router			/swagger.json [get]
//
// GetSwaggerJSON отдаёт сгенерированную OpenAPI-спецификацию в JSON.
func (s *Server) GetSwaggerJSON(c echo.Context) error {
	return c.File("docs/swagger.json")
}

// GetSwaggerYAML godoc
//
//	@Summary		Generated Swagger YAML
//	@Description	Returns generated OpenAPI documentation in YAML format.
//	@Tags			System
//	@Produce		text/plain
//	@Success		200	{string}	string
//	@Router			/swagger.yaml [get]
//
// GetSwaggerYAML отдаёт сгенерированную OpenAPI-спецификацию в YAML.
func (s *Server) GetSwaggerYAML(c echo.Context) error {
	c.Response().Header().Set(echo.HeaderContentType, "application/yaml; charset=UTF-8")
	return c.File("docs/swagger.yaml")
}
