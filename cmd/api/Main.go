package main

import (
	"log"
	"net/http"

	"github.com/Ipnu22Aris33/lms-go/internal/app"
	"github.com/Ipnu22Aris33/lms-go/internal/config"
	"github.com/Ipnu22Aris33/lms-go/internal/database"
)

func main() {
	application := app.New()
	cfg, err := config.Load()

	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}

	defer db.Close()
	
	log.Println("Database connected successfully")

	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: application.Handler,
	}

	log.Println("Starting server on " + cfg.AppPort)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
