package main

import (
	"context"
	"errors"
	"log"

	"github.com/labstack/echo/v4"
	"github.com/lpernett/godotenv"
	"github.com/sokolanvv/backend/api"
	"github.com/sokolanvv/backend/db"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	store, err := db.NewStore(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	_, err = store.CreateUser(ctx, "dog", "dog")
	if err != nil && !errors.Is(err, db.ErrUserExists) {
		log.Fatalf("seed user: %v", err)
	}

	validatorMW, err := api.NewValidatorMiddleware(store)
	if err != nil {
		log.Fatal(err)
	}

	e := echo.New()
	e.Use(validatorMW)

	server := api.NewServer(store)
	strictHandler := api.NewStrictHandler(server, nil)
	api.RegisterHandlers(e, strictHandler)

	log.Fatal(e.Start(":8080"))
}
