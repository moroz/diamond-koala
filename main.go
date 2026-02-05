package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moroz/diamond-koala/config"
	"github.com/moroz/diamond-koala/handlers"
)

func main() {
	db, err := pgxpool.New(context.Background(), config.DatabaseUrl)
	if err != nil {
		log.Fatal(err)
	}

	r := handlers.Router(db)

	log.Fatal(r.Start(":3000"))
}
