package handler

import (
	"errors"
	"sandbox/internal/service"
)

func humanizeServiceError(err error) string {
	switch {
	case errors.Is(err, service.ErrInvalidUserID):
		return "некорректный user_id"
	case errors.Is(err, service.ErrShortTitle):
		return "слишком мало символов"
	case errors.Is(err, service.ErrShortName):
		return "имя должно содержать минимум 2 символа"
	case errors.Is(err, service.ErrInvalidEmail):
		return "некорректный email"
	case errors.Is(err, service.ErrShortPassword):
		return "пароль должен содержать минимум 6 символов"
	default:
		return "внутренняя ошибка сервера"
	}
}
