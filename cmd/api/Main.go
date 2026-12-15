package main

import (
	"log"
	"net/http"

	"github.com/Ipnu22Aris33/lms-go/internal/app"
)

func main() {
	application := app.New()

	server := &http.Server{
		Addr:    ":8080",
		Handler: application.Handler,
	}

	log.Println("Starting server on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
