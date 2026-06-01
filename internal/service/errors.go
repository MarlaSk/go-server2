package service

import "errors"

var (
	ErrInvalidUserID      = errors.New("некорректный идентификатор пользователя")
	ErrShortTitle         = errors.New("слишком короткий заголовок")
	ErrShortName          = errors.New("слишком короткое имя")
	ErrInvalidEmail       = errors.New("некорректный email")
	ErrShortPassword      = errors.New("слишком короткий пароль")
	ErrUserAlreadyExists  = errors.New("пользователь уже существует")
	ErrUserNotFound       = errors.New("пользователь не найден")
	ErrInvalidCredentials = errors.New("неверные учетные данные")
	ErrTodoNotFound       = errors.New("задача не найдена")
	ErrForbidden          = errors.New("доступ запрещен")
)
