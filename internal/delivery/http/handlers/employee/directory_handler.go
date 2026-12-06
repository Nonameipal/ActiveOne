package employee

import (
	"net/http"

	"ActiveOne/internal/delivery/dto"
	"ActiveOne/internal/delivery/http/response"
	"ActiveOne/internal/service/ports"
)

type DirectoryHandler struct {
	svc ports.DirectoryService
}

func NewDirectoryHandler(svc ports.DirectoryService) *DirectoryHandler {
	return &DirectoryHandler{svc: svc}
}

// @Summary Отделы
// @Description Доступно: super_admin.
// @Tags Directories
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {array} dto.DepartmentResponse
// @Router /auth/departments [get]
func (h *DirectoryHandler) GetDepartments(w http.ResponseWriter, r *http.Request) {
	departments, err := h.svc.GetDepartments(r.Context())
	if err != nil {
		response.HandleError(w, err)
		return
	}
	items := make([]dto.DepartmentResponse, 0, len(departments))
	for i := range departments {
		items = append(items, dto.NewDepartmentResponse(&departments[i]))
	}
	response.WriteJSON(w, http.StatusOK, items)
}

// @Summary Подотделы
// @Description Все подотделы или подотделы одного отдела. Доступно: super_admin.
// @Tags Directories
// @Security ApiKeyAuth
// @Produce json
// @Param departmentId query int false "ID отдела"
// @Success 200 {array} dto.SubDepartmentResponse
// @Failure 400 {object} response.CommonError
// @Router /auth/sub-departments [get]
func (h *DirectoryHandler) GetSubDepartments(w http.ResponseWriter, r *http.Request) {
	departmentID, err := response.ParseOptionalQueryID(r, "departmentId")
	if err != nil {
		response.HandleError(w, err)
		return
	}
	subDepartments, err := h.svc.GetSubDepartments(r.Context(), departmentID)
	if err != nil {
		response.HandleError(w, err)
		return
	}
	items := make([]dto.SubDepartmentResponse, 0, len(subDepartments))
	for i := range subDepartments {
		items = append(items, dto.NewSubDepartmentResponse(&subDepartments[i]))
	}
	response.WriteJSON(w, http.StatusOK, items)
}

// @Summary Должности
// @Description Доступно: super_admin.
// @Tags Directories
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {array} dto.PositionResponse
// @Router /auth/positions [get]
func (h *DirectoryHandler) GetPositions(w http.ResponseWriter, r *http.Request) {
	positions, err := h.svc.GetPositions(r.Context())
	if err != nil {
		response.HandleError(w, err)
		return
	}
	items := make([]dto.PositionResponse, 0, len(positions))
	for i := range positions {
		items = append(items, dto.NewPositionResponse(&positions[i]))
	}
	response.WriteJSON(w, http.StatusOK, items)
}
