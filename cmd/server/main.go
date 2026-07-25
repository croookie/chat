package main

import (
	"fmt"
	"github.com/croookie/chatapp/internal/hub"
	"github.com/croookie/chatapp/internal/router"
	"net/http"
)

func main() {
	fmt.Println("starting server...")

	h := hub.New()
	go h.Run()

	http.ListenAndServe(":8080", router.New(h))

}
