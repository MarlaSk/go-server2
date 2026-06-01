package service

import (
	"context"
	"errors"
	"sandbox/internal/domain"
	"strings"
)

type TodoRepo interface {
	Create(ctx context.Context, todo domain.ToDo) (domain.ToDo, error)
	GetById(ctx context.Context, id int, userID int) (domain.ToDo, error)
}

type TodoService struct {
	repo TodoRepo
}

func NewTodoService(r TodoRepo) *TodoService {
	return &TodoService{
		repo: r,
	}
}

func (s *TodoService) Create(ctx context.Context, userID int, title string) (domain.ToDo, error) {
	if userID <= 0 {
		return domain.ToDo{}, ErrInvalidUserID
	}

	title = strings.TrimSpace(title)
	if len(title) < 3 {
		return domain.ToDo{}, ErrShortTitle
	}

	todo := domain.ToDo{
		UserId: userID,
		Title:  title,
	}

	createdTodo, err := s.repo.Create(ctx, todo)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return domain.ToDo{}, ErrUserNotFound
		}
		return domain.ToDo{}, err
	}

	return createdTodo, nil
}

func (s *TodoService) GetById(ctx context.Context, id int, userID int) (domain.ToDo, error) {
	if userID <= 0 {
		return domain.ToDo{}, ErrInvalidUserID
	}

	todo, err := s.repo.GetById(ctx, id, userID)
	if err != nil {
		if errors.Is(err, ErrTodoNotFound) {
			return domain.ToDo{}, ErrTodoNotFound
		}
		if errors.Is(err, ErrForbidden) {
			return domain.ToDo{}, ErrForbidden
		}
		return domain.ToDo{}, err
	}

	return todo, nil
}
