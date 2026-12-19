package main

import (
	"context"
	"log"

	"github.com/Ipnu22Aris33/lms-go/internal/config"
	"github.com/Ipnu22Aris33/lms-go/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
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
	seedUser(ctx, db, cfg)
}

func seedRole(ctx context.Context, db *pgxpool.Pool) {
	query := `
		INSERT INTO roles (code, description)
		VALUES
			('super_admin', 'Super Admin Role'),
			('admin', 'Administrator Role'),
    		('instructor', 'Instructor Role'),
      		('student', 'Student Role')
		ON CONFLICT (code) DO NOTHING
	`

	_, err := db.Exec(ctx, query)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Roles seeded successfully")
}

func seedUser(ctx context.Context, db *pgxpool.Pool, cfg *config.Config) error {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(cfg.SeedAdminPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	var roleID string

	err = db.QueryRow(ctx,
		`SELECT id FROM roles WHERE code = $1 AND deleted_at IS NULL`,
		cfg.SeedAdminRole,
	).Scan(&roleID)
	if err != nil {
		return err
	}

	query := `
        INSERT INTO users (name, email, password, role_id)
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (email) DO NOTHING
    `

	_, err = db.Exec(
		ctx,
		query,
		cfg.SeedAdminName,
		cfg.SeedAdminEmail,
		string(hashedPassword),
		roleID,
	)

	return err
}
