package main

import (
	"context"
	"log"

	"github.com/Ipnu22Aris33/lms-go/internal/config"
	"github.com/Ipnu22Aris33/lms-go/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg.DatabaseURL)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	ctx := context.Background()
	seedRole(ctx, db)
}

func seedRole(ctx context.Context, db *pgxpool.Pool) {
	query := `
		ISERT INTO roles (code, name, description) 
		VALUES 
			('admin', 'Administrator' , 'Administrator Role),
		ON CONFLICT (code) DO NOTHING
	`

	_, err := db.Exec(ctx, query)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Roles seeded successfully")
}
