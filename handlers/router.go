package handlers

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/moroz/diamond-koala/db/queries"
)

func Router(db queries.DBTX) *echo.Echo {
	r := echo.New()

	r.Use(middleware.RequestLogger())
	r.Use(middleware.RequestID())
	r.Use(middleware.CSRF())

	health := HealthController()
	r.GET("/health_check", health.Heartbeat)

	users := UserController(db)
	r.GET("/api/v1/users", users.Index)

	return r
}
