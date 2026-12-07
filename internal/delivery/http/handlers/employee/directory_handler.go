package employee

import (
	"net/http"

	"ActiveOne/internal/delivery/dto"
	"ActiveOne/internal/delivery/http/response"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/service/ports"
)

type DirectoryHandler struct {
	svc ports.DirectoryService
}

func NewDirectoryHandler(svc ports.DirectoryService) *DirectoryHandler {
	return &DirectoryHandler{svc: svc}
}

// @Summary Отделы
// @Description Доступно: любой авторизованный или X-Service-Key.
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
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
// @Description Все подотделы или подотделы одного отдела. Доступно: любой авторизованный или X-Service-Key.
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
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
// @Description Доступно: любой авторизованный или X-Service-Key.
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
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

// @Summary Добавить отдел
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
// @Accept json
// @Produce json
// @Param body body dto.DepartmentRequest true "Отдел"
// @Success 201 {object} dto.DepartmentResponse
// @Router /auth/departments [post]
func (h *DirectoryHandler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	var req dto.DepartmentRequest
	if !decode(w, r, &req) {
		return
	}
	department, err := h.svc.CreateDepartment(r.Context(), req)
	writeResult(w, http.StatusCreated, err, func() interface{} { return dto.NewDepartmentResponse(department) })
}

// @Summary Изменить отдел
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
// @Accept json
// @Produce json
// @Param id path int true "ID отдела"
// @Param body body dto.DepartmentRequest true "Отдел"
// @Success 200 {object} dto.DepartmentResponse
// @Router /auth/departments/{id} [patch]
func (h *DirectoryHandler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	var req dto.DepartmentRequest
	if !ok || !decode(w, r, &req) {
		return
	}
	department, err := h.svc.UpdateDepartment(r.Context(), id, req)
	writeResult(w, http.StatusOK, err, func() interface{} { return dto.NewDepartmentResponse(department) })
}

// @Summary Удалить отдел
// @Description Только если в нём нет сотрудников и подотделов, иначе 409.
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
// @Param id path int true "ID отдела"
// @Success 204
// @Router /auth/departments/{id} [delete]
func (h *DirectoryHandler) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	if id, ok := parseID(w, r); ok {
		writeDeleted(w, h.svc.DeleteDepartment(r.Context(), id))
	}
}

// @Summary Добавить подотдел
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
// @Accept json
// @Produce json
// @Param body body dto.SubDepartmentRequest true "Подотдел"
// @Success 201 {object} dto.SubDepartmentResponse
// @Router /auth/sub-departments [post]
func (h *DirectoryHandler) CreateSubDepartment(w http.ResponseWriter, r *http.Request) {
	var req dto.SubDepartmentRequest
	if !decode(w, r, &req) {
		return
	}
	subDepartment, err := h.svc.CreateSubDepartment(r.Context(), req)
	writeResult(w, http.StatusCreated, err, func() interface{} { return dto.NewSubDepartmentResponse(subDepartment) })
}

// @Summary Изменить подотдел
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
// @Accept json
// @Produce json
// @Param id path int true "ID подотдела"
// @Param body body dto.SubDepartmentRequest true "Подотдел"
// @Success 200 {object} dto.SubDepartmentResponse
// @Router /auth/sub-departments/{id} [patch]
func (h *DirectoryHandler) UpdateSubDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	var req dto.SubDepartmentRequest
	if !ok || !decode(w, r, &req) {
		return
	}
	subDepartment, err := h.svc.UpdateSubDepartment(r.Context(), id, req)
	writeResult(w, http.StatusOK, err, func() interface{} { return dto.NewSubDepartmentResponse(subDepartment) })
}

// @Summary Удалить подотдел
// @Description Только если в нём нет сотрудников, иначе 409.
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
// @Param id path int true "ID подотдела"
// @Success 204
// @Router /auth/sub-departments/{id} [delete]
func (h *DirectoryHandler) DeleteSubDepartment(w http.ResponseWriter, r *http.Request) {
	if id, ok := parseID(w, r); ok {
		writeDeleted(w, h.svc.DeleteSubDepartment(r.Context(), id))
	}
}

// @Summary Добавить должность
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
// @Accept json
// @Produce json
// @Param body body dto.PositionRequest true "Должность"
// @Success 201 {object} dto.PositionResponse
// @Router /auth/positions [post]
func (h *DirectoryHandler) CreatePosition(w http.ResponseWriter, r *http.Request) {
	var req dto.PositionRequest
	if !decode(w, r, &req) {
		return
	}
	position, err := h.svc.CreatePosition(r.Context(), req)
	writeResult(w, http.StatusCreated, err, func() interface{} { return dto.NewPositionResponse(position) })
}

// @Summary Изменить должность
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
// @Accept json
// @Produce json
// @Param id path int true "ID должности"
// @Param body body dto.PositionRequest true "Должность"
// @Success 200 {object} dto.PositionResponse
// @Router /auth/positions/{id} [patch]
func (h *DirectoryHandler) UpdatePosition(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	var req dto.PositionRequest
	if !ok || !decode(w, r, &req) {
		return
	}
	position, err := h.svc.UpdatePosition(r.Context(), id, req)
	writeResult(w, http.StatusOK, err, func() interface{} { return dto.NewPositionResponse(position) })
}

// @Summary Удалить должность
// @Description Только если на ней нет сотрудников, иначе 409.
// @Tags Directories
// @Security BearerAuth
// @Security ServiceKey
// @Param id path int true "ID должности"
// @Success 204
// @Router /auth/positions/{id} [delete]
func (h *DirectoryHandler) DeletePosition(w http.ResponseWriter, r *http.Request) {
	if id, ok := parseID(w, r); ok {
		writeDeleted(w, h.svc.DeletePosition(r.Context(), id))
	}
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := response.ParseID(r, "id")
	if err != nil {
		response.HandleError(w, err)
		return 0, false
	}
	return id, true
}

func decode(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	if err := response.DecodeJSON(w, r, v); err != nil {
		response.HandleError(w, errs.ErrInvalidRequestBody)
		return false
	}
	return true
}

func writeResult(w http.ResponseWriter, status int, err error, body func() interface{}) {
	if err != nil {
		response.HandleError(w, err)
		return
	}
	response.WriteJSON(w, status, body())
}

func writeDeleted(w http.ResponseWriter, err error) {
	if err != nil {
		response.HandleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
