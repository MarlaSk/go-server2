package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sandbox/internal/domain"
	"strings"
	"time"
)

var (
	ErrInvalidToken = errors.New("некорректный токен")
	ErrExpiredToken = errors.New("срок действия токена истек")
)

type Claims struct {
	UserID int       `json:"user_id"`
	Email  string    `json:"email"`
	Exp    time.Time `json:"exp"`
}

type TokenManager struct {
	secret []byte
	ttl    time.Duration
}

func NewTokenManager(secret string, ttl time.Duration) (*TokenManager, error) {
	if strings.TrimSpace(secret) == "" {
		return nil, errors.New("пустой секрет авторизации")
	}
	if ttl <= 0 {
		return nil, errors.New("некорректное время жизни токена")
	}

	return &TokenManager{
		secret: []byte(secret),
		ttl:    ttl,
	}, nil
}

func (m *TokenManager) Generate(user domain.User) (string, time.Time, error) {
	expiresAt := time.Now().Add(m.ttl).UTC()
	claims := Claims{
		UserID: user.Id,
		Email:  user.Email,
		Exp:    expiresAt,
	}

	payload, err := json.Marshal(claims)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("не удалось сериализовать claims: %w", err)
	}

	signature := m.sign(payload)
	token := base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(signature)

	return token, expiresAt, nil
}

func (m *TokenManager) Parse(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return Claims{}, ErrInvalidToken
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}

	expected := m.sign(payload)
	if !hmac.Equal(signature, expected) {
		return Claims{}, ErrInvalidToken
	}

	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, ErrInvalidToken
	}

	if claims.UserID <= 0 || claims.Email == "" {
		return Claims{}, ErrInvalidToken
	}
	if time.Now().UTC().After(claims.Exp) {
		return Claims{}, ErrExpiredToken
	}

	return claims, nil
}

func (m *TokenManager) sign(payload []byte) []byte {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write(payload)
	return mac.Sum(nil)
}
