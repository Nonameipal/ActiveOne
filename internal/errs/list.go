package errs

import "errors"

var (
	ErrInvalidRequestBody = errors.New("некорректное тело запроса")
	ErrNotFound           = errors.New("не найдено")
	ErrAlreadyExists      = errors.New("уже существует")
	ErrInUse              = errors.New("используется: есть привязанные записи")
	ErrUnauthorized       = errors.New("требуется авторизация")
	ErrAccessDenied       = errors.New("недостаточно прав")
	ErrInvalidCredentials = errors.New("неверный логин или пароль")
	ErrEmployeeNotFound   = errors.New("сотрудник не найден")
	ErrEmployeeInactive   = errors.New("сотрудник деактивирован")
	ErrTokenInvalid       = errors.New("токен недействителен")
	ErrTokenReused        = errors.New("токен уже использован, сессия отозвана")
	ErrADUnavailable      = errors.New("сервис аутентификации недоступен")
)
