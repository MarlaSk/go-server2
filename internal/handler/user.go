package handler

import (
	"errors"
	"log"
	"net/http"
	"sandbox/internal/auth"
	"sandbox/internal/domain"
	"sandbox/internal/service"
	"time"
)

type UserHandler struct {
	Service      *service.UserService
	TokenManager *auth.TokenManager
}

type RegisterUserInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginUserInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken string      `json:"access_token"`
	TokenType   string      `json:"token_type"`
	ExpiresAt   time.Time   `json:"expires_at"`
	User        domain.User `json:"user"`
}

func NewUserHandler(s *service.UserService, tokenManager *auth.TokenManager) *UserHandler {
	return &UserHandler{
		Service:      s,
		TokenManager: tokenManager,
	}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "неправильный метод")
		return
	}

	var input RegisterUserInput
	if err := decodeJSON(r, &input); err != nil {
		log.Printf("handler: ошибка декодирования запроса регистрации: %v", err)
		writeError(w, http.StatusBadRequest, "плохое тело")
		return
	}

	user, err := h.Service.Register(r.Context(), input.Name, input.Email, input.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrShortName),
			errors.Is(err, service.ErrInvalidEmail),
			errors.Is(err, service.ErrShortPassword):
			writeError(w, http.StatusBadRequest, humanizeServiceError(err))
		case errors.Is(err, service.ErrUserAlreadyExists):
			writeError(w, http.StatusConflict, "пользователь с таким email уже существует")
		default:
			log.Printf("handler: не удалось зарегистрировать пользователя: %v", err)
			writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
		}
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "неправильный метод")
		return
	}

	var input LoginUserInput
	if err := decodeJSON(r, &input); err != nil {
		log.Printf("handler: ошибка декодирования запроса входа: %v", err)
		writeError(w, http.StatusBadRequest, "плохое тело")
		return
	}

	user, err := h.Service.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			writeError(w, http.StatusUnauthorized, "неверный email или пароль")
		default:
			log.Printf("handler: не удалось выполнить вход: %v", err)
			writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
		}
		return
	}

	token, expiresAt, err := h.TokenManager.Generate(user)
	if err != nil {
		log.Printf("handler: не удалось сгенерировать токен: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
		return
	}

	writeJSON(w, http.StatusOK, LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresAt:   expiresAt,
		User:        user,
	})
}
