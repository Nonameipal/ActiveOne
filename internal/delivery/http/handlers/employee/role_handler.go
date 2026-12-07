package employee

import (
	"net/http"

	authlib "github.com/Nonameipal/AO"
	"github.com/gorilla/mux"

	"ActiveOne/internal/delivery/dto"
	"ActiveOne/internal/delivery/http/response"
	"ActiveOne/internal/domain"
	"ActiveOne/internal/service/ports"
)

type RoleHandler struct {
	svc ports.RoleService
}

func NewRoleHandler(svc ports.RoleService) *RoleHandler {
	return &RoleHandler{svc: svc}
}

// @Summary Сервисы и их роли
// @Description adminRole выдаёт только super_admin. Доступно: любой авторизованный или X-Service-Key.
// @Tags Roles
// @Security BearerAuth
// @Security ServiceKey
// @Produce json
// @Success 200 {array} domain.Service
// @Router /auth/roles [get]
func (h *RoleHandler) GetServices(w http.ResponseWriter, _ *http.Request) {
	response.WriteJSON(w, http.StatusOK, domain.Services)
}

// @Summary Роли сотрудника
// @Description super_admin и X-Service-Key видят все роли, админ сервиса — только роли своего сервиса.
// @Tags Roles
// @Security BearerAuth
// @Security ServiceKey
// @Produce json
// @Param id path int true "ID сотрудника"
// @Success 200 {array} domain.EmployeeRole
// @Failure 403 {object} response.CommonError
// @Router /auth/employees/{id}/roles [get]
func (h *RoleHandler) GetByEmployee(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	roles, err := h.svc.GetByEmployee(r.Context(), actor(r), id)
	writeResult(w, http.StatusOK, err, func() interface{} { return roles })
}

// @Summary История ролей сотрудника
// @Description Кто, когда и какую роль выдал (added) или снял (removed), новые записи первыми. changedBy = null — изменение через X-Service-Key.
// @Tags Roles
// @Security BearerAuth
// @Security ServiceKey
// @Produce json
// @Param id path int true "ID сотрудника"
// @Success 200 {array} domain.RoleHistory
// @Failure 403 {object} response.CommonError
// @Router /auth/employees/{id}/roles/history [get]
func (h *RoleHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	history, err := h.svc.GetHistory(r.Context(), actor(r), id)
	writeResult(w, http.StatusOK, err, func() interface{} { return history })
}

// @Summary Выдать роль в сервисе
// @Description Добавляет роль к уже имеющимся; повторная выдача ничего не меняет. super_admin — любую роль. Админ сервиса — роли своего сервиса, кроме adminRole, и не меняет роли другого админа. Роль попадает в токен при следующем обновлении.
// @Tags Roles
// @Security BearerAuth
// @Security ServiceKey
// @Accept json
// @Produce json
// @Param id path int true "ID сотрудника"
// @Param service path string true "Сервис: post, currency, onboarding"
// @Param body body dto.SetRoleRequest true "Роль"
// @Success 201 {object} domain.EmployeeRole
// @Failure 400 {object} response.CommonError
// @Failure 403 {object} response.CommonError
// @Failure 404 {object} response.CommonError
// @Router /auth/employees/{id}/roles/{service} [post]
func (h *RoleHandler) Add(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	var req dto.SetRoleRequest
	if !ok || !decode(w, r, &req) {
		return
	}
	role, err := h.svc.Add(r.Context(), actor(r), id, mux.Vars(r)["service"], req.Role)
	writeResult(w, http.StatusCreated, err, func() interface{} { return role })
}

// @Summary Снять роль в сервисе
// @Description Права те же, что при выдаче роли.
// @Tags Roles
// @Security BearerAuth
// @Security ServiceKey
// @Param id path int true "ID сотрудника"
// @Param service path string true "Сервис: post, currency, onboarding"
// @Param role path string true "Роль"
// @Success 204
// @Failure 403 {object} response.CommonError
// @Failure 404 {object} response.CommonError
// @Router /auth/employees/{id}/roles/{service}/{role} [delete]
func (h *RoleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	vars := mux.Vars(r)
	writeDeleted(w, h.svc.Delete(r.Context(), actor(r), id, vars["service"], vars["role"]))
}

// actor — сотрудник из токена; nil, если запрос пришёл с X-Service-Key.
func actor(r *http.Request) *authlib.Claims {
	claims, _ := authlib.ClaimsFromContext(r.Context())
	return claims
}
