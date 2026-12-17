package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/dto"
	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/service"
)

type PermissionHandler struct {
	service *service.PermissionService
}

func NewPermissionHandler(service *service.PermissionService) *PermissionHandler {
	return &PermissionHandler{
		service: service,
	}
}

func (h *PermissionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePermissionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	permission, err := h.service.Create(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(permission)
}
