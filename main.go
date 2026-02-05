package main

import (
	"fmt"
	"log"

	"github.com/labstack/echo/v5"
)

func helloWorld(c *echo.Context) error {
	fmt.Fprintf(c.Response(), "<h1>Hello world!</h1>")
	return nil
}

func main() {
	r := echo.New()

	r.GET("/", helloWorld)

	log.Fatal(r.Start(":3000"))
}
