package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sandbox/internal/auth"
	"sandbox/internal/config"
	"sandbox/internal/handler"
	"sandbox/internal/middleware"
	"sandbox/internal/service"
	"sandbox/internal/storage"
	"syscall"
	"time"

	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.Load("config/config.json")
	if err != nil {
		log.Fatalf("не удалось загрузить конфиг: %v", err)
	}

	db, err := sql.Open("postgres", cfg.GetDatabaseDSN())
	if err != nil {
		log.Fatalf("не удалось открыть базу данных: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("не удалось проверить подключение к базе данных: %v", err)
	}

	if err := storage.CreateUserTable(context.Background(), db); err != nil {
		log.Fatalf("не удалось инициализировать таблицу пользователей: %v", err)
	}
	if err := storage.CreateTodoTable(context.Background(), db); err != nil {
		log.Fatalf("не удалось инициализировать таблицу задач: %v", err)
	}

	tokenManager, err := auth.NewTokenManager(cfg.Auth.Secret, time.Duration(cfg.Auth.TokenTTLHours)*time.Hour)
	if err != nil {
		log.Fatalf("не удалось инициализировать менеджер токенов: %v", err)
	}

	repo := storage.NewPostgresRepo(db)
	todoService := service.NewTodoService(repo)
	userService := service.NewUserService(repo)
	todoHandler := handler.NewTodoHandler(todoService)
	userHandler := handler.NewUserHandler(userService, tokenManager)
	mux := http.NewServeMux()

	mux.HandleFunc("/ping", middleware.Logging(todoHandler.Health))
	mux.HandleFunc("/create", middleware.Logging(middleware.WithAuth(tokenManager, todoHandler.CreateToDo)))
	mux.HandleFunc("/todo/", middleware.Logging(middleware.WithAuth(tokenManager, todoHandler.GetToDoById)))
	mux.HandleFunc("/login", middleware.Logging(userHandler.Login))
	mux.HandleFunc("/register", middleware.Logging(userHandler.Register))

	server := &http.Server{
		Addr:         cfg.GetServerPort(),
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 10,
		IdleTimeout:  time.Second * 60,
	}

	// грейсфул шатдаун
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("http: запуск сервера на %s", server.Addr)
		serverErr <- server.ListenAndServe()
	}()

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()
	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http: сервер остановлен с ошибкой: %v", err)
		}
	case <-stopCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second*10)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Fatalf("http: не удалось корректно остановить сервер: %v", err)
		}
	}
}
