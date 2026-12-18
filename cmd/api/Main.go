package main
	
import (
	"log"
	"net/http"

	"github.com/Ipnu22Aris33/lms-go/internal/config"
	"github.com/Ipnu22Aris33/lms-go/internal/database"
)

func main() {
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

	router := NewRouter(db)

	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	log.Println("Starting server on " + cfg.AppPort)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
