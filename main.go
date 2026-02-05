package main

import (
	"log"

	"github.com/moroz/diamond-koala/handlers"
)

func main() {
	r := handlers.Router()

	log.Fatal(r.Start(":3000"))
}
