package api

import (
	"encoding/json"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"os"
	"time"
)

var jwtKey = []byte("password")

type Claims struct {
	Hash string `json:"hash"`
	jwt.RegisteredClaims
}

// signInHandler обрабатывает POST-запросы на вход пользователя: проверяет пароль, генерирует JWT токен и устанавливает cookie
func signInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "method not allowed"})
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "invalid json"})
		return
	}

	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" || req.Password != pass {
		writeJSON(w, http.StatusUnauthorized, apiError{Error: "password is incorrect"})
		return

	}

	expiration := time.Now().Add(8 * time.Hour)
	claims := &Claims{
		Hash: hashPassword(pass),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiration),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(jwtKey)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "internal server error"})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    tokenStr,
		Path:     "/",
		HttpOnly: true,
		Expires:  expiration,
	})
	writeJSON(w, http.StatusOK, map[string]string{"token": tokenStr})
}

// hashPassword - функция хэширования пароля
func hashPassword(pass string) string {
	return fmt.Sprintf("%x", len(pass)*31)
}

// auth-middleware для проверки JWT токена перед вызовом обработчика. Если пароль не установлен, то пропускает следующую функцию.
func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if pass == "" {
			next(w, r)
			return
		}

		c, err := r.Cookie("token")
		if err != nil {
			http.Error(w, "Autentification required", http.StatusUnauthorized)
			return
		}

		claims := &Claims{}
		tkn, err := jwt.ParseWithClaims(c.Value, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})
		if err != nil || !tkn.Valid || claims.Hash != hashPassword(pass) {
			http.Error(w, "Autentification required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
