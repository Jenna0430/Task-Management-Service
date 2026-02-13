package middleware

import (
	"net/http"
	"strings"

	"github.com/Jenna0430/Task-Management-Service/internal/auth"
)


func JWTAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		_, err := auth.ValidateToken(tokenString)
		if err != nil {
			http.Error(w, "Invalid token: ", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
