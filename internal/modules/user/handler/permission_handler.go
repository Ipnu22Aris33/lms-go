package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/dto"
	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/service"
	response "github.com/Ipnu22Aris33/lms-go/internal/shared"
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
		response.HTTPResError(w, http.StatusBadRequest, "Invalid Request Body")
		return
	}

	permission, err := h.service.Create(r.Context(), req)
	if err != nil {
		response.HTTPResError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.HTTPResJSON(w, http.StatusCreated, permission)
}
