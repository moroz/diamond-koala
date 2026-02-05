package handlers

import "github.com/labstack/echo/v5"

type healthController struct{}

func HealthController() *healthController {
	return &healthController{}
}

func (cc *healthController) Heartbeat(c *echo.Context) error {
	return c.JSON(200, map[string]any{
		"status": 200,
	})
}
