package employee

import (
	"net/http"

	"ActiveOne/internal/delivery/dto"
	"ActiveOne/internal/delivery/http/middleware"
	"ActiveOne/internal/delivery/http/response"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/service"
	"ActiveOne/internal/service/ports"
)

type EmployeeHandler struct {
	svc ports.EmployeeService
}

func NewEmployeeHandler(svc ports.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{svc: svc}
}

// @Summary Мои данные
// @Description Данные текущего сотрудника из БД. Доступно всем авторизованным.
// @Tags Employees
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {object} dto.EmployeeResponse
// @Failure 401 {object} response.CommonError
// @Router /auth/me [get]
func (h *EmployeeHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		response.HandleError(w, errs.ErrUnauthorized)
		return
	}
	employee, err := h.svc.GetByID(r.Context(), claims.EmployeeID)
	if err != nil {
		response.HandleError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, dto.NewEmployeeResponse(employee))
}

// @Summary Сотрудник по ID
// @Description Доступно: super_admin.
// @Tags Employees
// @Security ApiKeyAuth
// @Produce json
// @Param id path int true "ID сотрудника"
// @Success 200 {object} dto.EmployeeResponse
// @Failure 400 {object} response.CommonError
// @Failure 403 {object} response.CommonError
// @Failure 404 {object} response.CommonError
// @Router /auth/employees/{id} [get]
func (h *EmployeeHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := response.ParseID(r, "id")
	if err != nil {
		response.HandleError(w, err)
		return
	}
	employee, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		response.HandleError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, dto.NewEmployeeResponse(employee))
}

// @Summary Список сотрудников
// @Description Все сотрудники по 20 на страницу, сортировка по ID. Доступно: super_admin.
// @Tags Employees
// @Security ApiKeyAuth
// @Produce json
// @Param page query int false "Номер страницы, с 1"
// @Success 200 {object} dto.EmployeeListResponse
// @Failure 400 {object} response.CommonError
// @Failure 403 {object} response.CommonError
// @Router /auth/employees [get]
func (h *EmployeeHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	page, err := response.ParsePage(r)
	if err != nil {
		response.HandleError(w, err)
		return
	}
	employees, total, err := h.svc.GetPage(r.Context(), page)
	if err != nil {
		response.HandleError(w, err)
		return
	}
	items := make([]dto.EmployeeResponse, 0, len(employees))
	for i := range employees {
		items = append(items, dto.NewEmployeeResponse(&employees[i]))
	}
	response.WriteJSON(w, http.StatusOK, dto.EmployeeListResponse{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: service.EmployeesPageSize,
	})
}
