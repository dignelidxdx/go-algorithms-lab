package main

import (
	"log"
	"net/http"
	"time"

	"github.com/dignelidxdx/go-algorithms-lab/internal/controller"
	"github.com/dignelidxdx/go-algorithms-lab/internal/repository"
	"github.com/dignelidxdx/go-algorithms-lab/internal/router"
	"github.com/dignelidxdx/go-algorithms-lab/internal/service"
)

func main() {
	// Composition root: concrete implementations are created and injected here.
	repo := repository.NewMemory()
	app := service.New(repo)
	httpController := controller.New(app)
	handler := router.New(httpController)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("server listening on :8080")
	log.Fatal(server.ListenAndServe())
}
