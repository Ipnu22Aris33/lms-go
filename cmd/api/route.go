package main

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	handler "github.com/Ipnu22Aris33/lms-go/internal/modules/user/handler"
	repo "github.com/Ipnu22Aris33/lms-go/internal/modules/user/repository/postgres"
	service "github.com/Ipnu22Aris33/lms-go/internal/modules/user/service"
)

func NewRouter(db *pgxpool.Pool) *chi.Mux {
	r := chi.NewRouter()

	// Permission
	permissionRepo := repo.NewPermissionRepo(db)
	permissionSvc := service.NewPermissionService(permissionRepo)
	permissionHdl := handler.NewPermissionHandler(permissionSvc)

	//Role
	roleRepo := repo.NewRoleRepo(db)
	roleSvc := service.NewRoleService(roleRepo)
	roleHdl := handler.NewRoleHandler(roleSvc)

	//Routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/permissions", func(r chi.Router) {
			r.Post("/", permissionHdl.Create)
		})
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "Application/json")
			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(map[string]string{
				"status":  "healthy",
				"message": "API is running",
			})
		})
		r.Route("/roles", func(r chi.Router) {
			r.Get("/", roleHdl.FindAll)
			r.Get("/{id}", roleHdl.FindByID)
			r.Get("/code/{code}", roleHdl.FindByCode)
		})
	})

	return r
}
