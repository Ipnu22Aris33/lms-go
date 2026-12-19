package handler

import (
	"net/http"

	"github.com/Ipnu22Aris33/lms-go/internal/modules/user/service"
	response "github.com/Ipnu22Aris33/lms-go/internal/shared"
	"github.com/go-chi/chi/v5"
)

type RoleHandler struct {
	service *service.RoleService
}

func NewRoleHandler(service *service.RoleService) *RoleHandler {
	return &RoleHandler{service: service}
}

func (h *RoleHandler) FindByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	role, err := h.service.FindByID(r.Context(), id)

	if err != nil {
		response.HTTPResError(w, err)
		return
	}

	response.HTTPResSuccess(w, http.StatusOK, response.SuccessResponse{
		Message: "Successfully fetched role",
		Data:    role,
	})
}

func (h *RoleHandler) FindByCode(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "code")

	role, err := h.service.FindByCode(r.Context(), id)

	if err != nil {
		response.HTTPResError(w, err)
		return
	}

	response.HTTPResSuccess(w, http.StatusOK, response.SuccessResponse{
		Message: "Successfully fetched role",
		Data:    role,
	})
}

func (h *RoleHandler) FindAll(w http.ResponseWriter, r *http.Request) {
	roles, err := h.service.FindAll(r.Context())

	if err != nil {
		response.HTTPResError(w, err)
		return
	}

	response.HTTPResSuccess(w, http.StatusOK, response.SuccessResponse{
		Message: "Successfully fetched roles",
		Data:    roles,
		Meta: response.ResponseMeta{
			Total: len(roles),
		},
	})
}
