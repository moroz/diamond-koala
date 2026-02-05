package handlers

import (
	"github.com/labstack/echo/v5"
	"github.com/moroz/diamond-koala/db/queries"
)

type userController struct {
	db queries.DBTX
}

func UserController(db queries.DBTX) *userController {
	return &userController{db}
}

func (cc *userController) Index(c *echo.Context) error {
	users, err := queries.New(cc.db).ListUsers(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(200, struct {
		Data []*queries.User `json:"data"`
	}{users})
}
