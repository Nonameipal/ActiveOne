package response

import (
	"errors"
	"net/http"

	"ActiveOne/internal/errs"
	"ActiveOne/internal/logger"
)

// HandleError выбирает HTTP-код только по errors.Is, текст ошибки на код не влияет.
// Неизвестные ошибки логируются, а клиенту уходит общее сообщение без подробностей.
func HandleError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}
	switch {
	case errors.Is(err, errs.ErrInvalidRequestBody):
		WriteJSON(w, http.StatusBadRequest, CommonError{Error: err.Error()})
	case errors.Is(err, errs.ErrInvalidCredentials),
		errors.Is(err, errs.ErrUnauthorized),
		errors.Is(err, errs.ErrTokenInvalid),
		errors.Is(err, errs.ErrTokenReused):
		WriteJSON(w, http.StatusUnauthorized, CommonError{Error: err.Error()})
	case errors.Is(err, errs.ErrAccessDenied),
		errors.Is(err, errs.ErrEmployeeNotFound),
		errors.Is(err, errs.ErrEmployeeInactive):
		WriteJSON(w, http.StatusForbidden, CommonError{Error: err.Error()})
	case errors.Is(err, errs.ErrNotFound):
		WriteJSON(w, http.StatusNotFound, CommonError{Error: err.Error()})
	case errors.Is(err, errs.ErrAlreadyExists),
		errors.Is(err, errs.ErrInUse):
		WriteJSON(w, http.StatusConflict, CommonError{Error: err.Error()})
	case errors.Is(err, errs.ErrADUnavailable):
		WriteJSON(w, http.StatusServiceUnavailable, CommonError{Error: err.Error()})
	default:
		logger.GetLogger().Error().Err(err).Msg("internal error")
		WriteJSON(w, http.StatusInternalServerError, CommonError{Error: "внутренняя ошибка сервера"})
	}
}
