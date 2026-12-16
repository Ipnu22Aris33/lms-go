package main

import (
	"log"
	"net/http"

	"github.com/Ipnu22Aris33/lms-go/internal/app"
	"github.com/Ipnu22Aris33/lms-go/internal/config"
)

func main() {
	application := app.New()

	cfg, err := config.Load()

	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: application.Handler,
	}

	log.Println("Starting server on " + cfg.AppPort)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
