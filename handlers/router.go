package handlers

import (
	"fmt"

	"github.com/labstack/echo/v5"
)

func helloWorld(c *echo.Context) error {
	fmt.Fprintf(c.Response(), "<h1>Hello world!</h1>")
	return nil
}

func Router() *echo.Echo {
	r := echo.New()

	health := HealthController()
	r.GET("/health_check", health.Heartbeat)

	return r
}
