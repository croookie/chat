package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/croookie/chatapp/internal/hub"
	"github.com/croookie/chatapp/internal/router"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	fmt.Println("starting server...")

	config := os.Getenv("DBSTRING")
	pool, err := pgxpool.New(context.Background(), config)
	if err != nil {
		fmt.Printf("invalid DBSTRING: %v\n", err)
		return
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		fmt.Printf("unable to connect to database: %v\n", err)
		return
	}

	h := hub.New(pool)
	go h.Run()

	err = http.ListenAndServe(":8080", router.New(h, pool))
	if err != nil {
		fmt.Println(err)
		return
	}
}
