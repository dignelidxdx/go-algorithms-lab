package main

import (
	"log"
	"net/http"

	"github.com/dignelidxdx/go-algorithms-lab/internal/controller"
	"github.com/dignelidxdx/go-algorithms-lab/internal/repository"
	"github.com/dignelidxdx/go-algorithms-lab/internal/service"
)

func main() {
	// Composition root: concrete implementations are created and injected here.
	repo := repository.NewMemory()
	app := service.New(repo)
	handler := controller.New(app)

	log.Println("server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
