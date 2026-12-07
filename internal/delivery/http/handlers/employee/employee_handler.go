package employee

import (
	"net/http"
	"strings"

	authlib "github.com/Nonameipal/AO"

	"ActiveOne/internal/delivery/dto"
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
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dto.EmployeeResponse
// @Failure 401 {object} response.CommonError
// @Router /auth/me [get]
func (h *EmployeeHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := authlib.ClaimsFromContext(r.Context())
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
// @Security BearerAuth
// @Security ServiceKey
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
// @Description По 20 на страницу, сортировка по ID. С logins — все найденные (до 100) без страниц, включая деактивированных. С search или service — только активные.
// @Description Доступно: super_admin, X-Service-Key и админы сервисов (у них в roles только роли их сервиса).
// @Tags Employees
// @Security BearerAuth
// @Security ServiceKey
// @Produce json
// @Param page query int false "Номер страницы, с 1"
// @Param logins query string false "Логины через запятую: HKamilov,AAliev"
// @Param service query string false "Только сотрудники с ролью в сервисе: post, currency, onboarding"
// @Param roles query string false "Роли через запятую, вместе с service: currency_control,currency_controller"
// @Param search query string false "Часть имени, фамилии или логина"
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
	filter := ports.EmployeeFilter{
		Logins:  response.ParseCSV(r, "logins"),
		Service: strings.TrimSpace(r.URL.Query().Get("service")),
		Roles:   response.ParseCSV(r, "roles"),
		Search:  strings.TrimSpace(r.URL.Query().Get("search")),
	}
	employees, total, err := h.svc.GetPage(r.Context(), actor(r), filter, page)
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

// @Summary Добавить сотрудника
// @Description userId генерируется, isActive = true, role по умолчанию basic. Доступно: super_admin или X-Service-Key.
// @Tags Employees
// @Security BearerAuth
// @Security ServiceKey
// @Accept json
// @Produce json
// @Param body body dto.CreateEmployeeRequest true "Сотрудник"
// @Success 201 {object} dto.EmployeeResponse
// @Failure 400 {object} response.CommonError
// @Failure 409 {object} response.CommonError "Логин (часть email до @) уже занят"
// @Router /auth/employees [post]
func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateEmployeeRequest
	if !decode(w, r, &req) {
		return
	}
	employee, err := h.svc.Create(r.Context(), req)
	writeResult(w, http.StatusCreated, err, func() interface{} { return dto.NewEmployeeResponse(employee) })
}

// @Summary Изменить сотрудника
// @Description Меняются только присланные поля. isActive=false запрещает вход и закрывает все сессии. Доступно: super_admin или X-Service-Key.
// @Tags Employees
// @Security BearerAuth
// @Security ServiceKey
// @Accept json
// @Produce json
// @Param id path int true "ID сотрудника"
// @Param body body dto.UpdateEmployeeRequest true "Изменяемые поля"
// @Success 200 {object} dto.EmployeeResponse
// @Failure 400 {object} response.CommonError
// @Failure 404 {object} response.CommonError
// @Failure 409 {object} response.CommonError
// @Router /auth/employees/{id} [patch]
func (h *EmployeeHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	var req dto.UpdateEmployeeRequest
	if !ok || !decode(w, r, &req) {
		return
	}
	employee, err := h.svc.Update(r.Context(), id, req)
	writeResult(w, http.StatusOK, err, func() interface{} { return dto.NewEmployeeResponse(employee) })
}
