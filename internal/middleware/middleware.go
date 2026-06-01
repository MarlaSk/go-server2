package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sandbox/internal/auth"
	"strings"
	"time"
)

type contextKey string

const userIDKey contextKey = "user_id"

func Logging(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		log.Printf("http: начат запрос %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(recorder, r)
		log.Printf(
			"http: завершен запрос %s %s status=%d bytes=%d duration=%s",
			r.Method,
			r.URL.Path,
			recorder.status,
			recorder.bytes,
			time.Since(start),
		)
	}
}

func WithAuth(tokenManager *auth.TokenManager, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, err := bearerTokenFromRequest(r)
		if err != nil {
			log.Printf("middleware: отсутствует bearer-токен для %s %s", r.Method, r.URL.Path)
			http.Error(w, "пользователь не авторизован", http.StatusUnauthorized)
			return
		}

		claims, err := tokenManager.Parse(token)
		if err != nil {
			log.Printf("middleware: некорректный bearer-токен для %s %s: %v", r.Method, r.URL.Path, err)
			if errors.Is(err, auth.ErrExpiredToken) {
				http.Error(w, "срок действия токена истек", http.StatusUnauthorized)
				return
			}
			http.Error(w, "некорректный токен", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func UserIDFromContext(ctx context.Context) (int, bool) {
	userID, ok := ctx.Value(userIDKey).(int)
	return userID, ok
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(data []byte) (int, error) {
	size, err := r.ResponseWriter.Write(data)
	r.bytes += size
	return size, err
}

func bearerTokenFromRequest(r *http.Request) (string, error) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return "", errors.New("отсутствует заголовок авторизации")
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", errors.New("некорректная схема авторизации")
	}

	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	if token == "" {
		return "", errors.New("пустой bearer-токен")
	}

	return token, nil
}
