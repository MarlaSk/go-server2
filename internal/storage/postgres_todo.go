package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"sandbox/internal/domain"
	"sandbox/internal/service"
	"strings"
)

type PostgresRepo struct {
	db *sql.DB
}

func NewPostgresRepo(db *sql.DB) *PostgresRepo {
	return &PostgresRepo{
		db: db,
	}
}

func (r *PostgresRepo) Create(ctx context.Context, todo domain.ToDo) (domain.ToDo, error) {
	query := `INSERT INTO todos (user_id, title, completed) VALUES ($1, $2, $3) RETURNING id, user_id, title, completed`
	row := r.db.QueryRowContext(ctx, query, todo.UserId, todo.Title, todo.Completed)
	if err := row.Scan(&todo.Id, &todo.UserId, &todo.Title, &todo.Completed); err != nil {
		log.Printf("storage: не удалось создать задачу для user_id=%d: %v", todo.UserId, err)
		if strings.Contains(err.Error(), "violates foreign key constraint") {
			return domain.ToDo{}, service.ErrUserNotFound
		}
		return domain.ToDo{}, err
	}
	return todo, nil
}

func (r *PostgresRepo) GetById(ctx context.Context, id int, userID int) (domain.ToDo, error) {
	query := `SELECT id, user_id, title, completed FROM todos WHERE id = $1 AND user_id = $2`

	var todo domain.ToDo
	row := r.db.QueryRowContext(ctx, query, id, userID)
	if err := row.Scan(&todo.Id, &todo.UserId, &todo.Title, &todo.Completed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ToDo{}, service.ErrTodoNotFound
		}
		log.Printf("storage: не удалось получить задачу по id=%d: %v", id, err)
		return domain.ToDo{}, err
	}

	if todo.UserId != userID {
		log.Printf("storage: user_id=%d попытался получить доступ к todo_id=%d, принадлежащей user_id=%d", userID, id, todo.UserId)
		return domain.ToDo{}, service.ErrForbidden
	}

	return todo, nil
}

func CreateTodoTable(ctx context.Context, db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS todos (
		id SERIAL PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id),
		title TEXT NOT NULL,
		completed BOOLEAN DEFAULT FALSE
	);
	`
	_, err := db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("не удалось создать таблицу задач: %w", err)
	}

	return nil
}
