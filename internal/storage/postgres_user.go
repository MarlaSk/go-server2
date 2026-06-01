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

func (r *PostgresRepo) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	query := `
	INSERT INTO users (name, email, password_hash)
	VALUES ($1, $2, $3)
	RETURNING id, name, email, created_at
	`

	row := r.db.QueryRowContext(ctx, query, user.Name, user.Email, user.PasswordHash)
	if err := row.Scan(&user.Id, &user.Name, &user.Email, &user.CreatedAt); err != nil {
		log.Printf("storage: не удалось создать пользователя с email=%s: %v", user.Email, err)
		if strings.Contains(err.Error(), "duplicate key value") {
			return domain.User{}, service.ErrUserAlreadyExists
		}
		return domain.User{}, err
	}

	return user, nil
}

func (r *PostgresRepo) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	query := `
	SELECT id, name, email, password_hash, created_at
	FROM users
	WHERE email = $1
	`

	var user domain.User
	row := r.db.QueryRowContext(ctx, query, email)
	if err := row.Scan(&user.Id, &user.Name, &user.Email, &user.PasswordHash, &user.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, service.ErrUserNotFound
		}
			log.Printf("storage: не удалось получить пользователя по email=%s: %v", email, err)
		return domain.User{}, err
	}

	return user, nil
}

func CreateUserTable(ctx context.Context, db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	`

	_, err := db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("не удалось создать таблицу пользователей: %w", err)
	}

	return nil
}
