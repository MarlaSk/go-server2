package handler

import (
	"errors"
	"log"
	"net/http"
	"sandbox/internal/middleware"
	"sandbox/internal/service"
	"strconv"
	"strings"
)

type ToDoHandler struct {
	Service *service.TodoService
}

type TodoInput struct {
	Title string `json:"title"`
}

func NewTodoHandler(s *service.TodoService) *ToDoHandler {
	return &ToDoHandler{
		Service: s,
	}
}

func (h *ToDoHandler) Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "неправильный метод")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *ToDoHandler) CreateToDo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "неправильный метод")
		return
	}

	var input TodoInput
	if err := decodeJSON(r, &input); err != nil {
		log.Printf("handler: ошибка декодирования запроса создания задачи: %v", err)
		writeError(w, http.StatusBadRequest, "плохое тело")
		return
	}

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "пользователь не авторизован")
		return
	}

	todo, err := h.Service.Create(r.Context(), userID, input.Title)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidUserID), errors.Is(err, service.ErrShortTitle):
			writeError(w, http.StatusBadRequest, humanizeServiceError(err))
		case errors.Is(err, service.ErrUserNotFound):
			writeError(w, http.StatusNotFound, "пользователь не найден")
		default:
			log.Printf("handler: не удалось создать задачу: %v", err)
			writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
		}
		return
	}

	writeJSON(w, http.StatusCreated, todo)
}

func (h *ToDoHandler) GetToDoById(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "неправильный метод")
		return
	}

	id, err := getIDFromPath(r.URL.Path, "/todo/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "неправильный id")
		return
	}

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "пользователь не авторизован")
		return
	}

	todo, err := h.Service.GetById(r.Context(), id, userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidUserID):
			writeError(w, http.StatusUnauthorized, "пользователь не авторизован")
		case errors.Is(err, service.ErrTodoNotFound):
			writeError(w, http.StatusNotFound, "задача не найдена")
		case errors.Is(err, service.ErrForbidden):
			writeError(w, http.StatusForbidden, "доступ запрещен")
		default:
			log.Printf("handler: не удалось получить задачу: %v", err)
			writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
		}
		return
	}

	writeJSON(w, http.StatusOK, todo)
}

func getIDFromPath(path string, prefix string) (int, error) {
	idStr := strings.TrimPrefix(path, prefix)
	return strconv.Atoi(idStr)
}
