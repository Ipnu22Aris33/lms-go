package main

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	permissionHandler "github.com/Ipnu22Aris33/lms-go/internal/modules/user/handler"
	permissionRepository "github.com/Ipnu22Aris33/lms-go/internal/modules/user/repository/postgres"
	permissionService "github.com/Ipnu22Aris33/lms-go/internal/modules/user/service"
)

func NewRouter(db *pgxpool.Pool) *chi.Mux {
	r := chi.NewRouter()

	// Permission
	permissionRepo := permissionRepository.NewPermissionRepository(db)
	permissionSvc := permissionService.NewPermissionService(permissionRepo)
	permissionHdl := permissionHandler.NewPermissionHandler(permissionSvc)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/permissions", func(r chi.Router) {
			r.Post("/", permissionHdl.Create)
		})
	})

	return r
}
