package middlewares

import (
	"context"
	"log"
	"net/http"
	"strings"

	"walletapi/auth"
	"walletapi/utils"
)

type contextKey string

const userIDContextKey contextKey = "userID"

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			log.Printf("[WARN] Auth: Missing or invalid Authorization header for %s %s", r.Method, r.URL.Path)
			utils.WriteJSONError(w, http.StatusUnauthorized, "Token faltante o inválido")
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		userID, err := auth.ParseToken(token)
		if err != nil {
			log.Printf("[WARN] Auth: Token parsing failed - %v", err)
			utils.WriteJSONError(w, http.StatusUnauthorized, "Token faltante o inválido")
			return
		}

		log.Printf("[INFO] Auth: Token validated for User ID %d accessing %s %s", userID, r.Method, r.URL.Path)
		ctx := context.WithValue(r.Context(), userIDContextKey, userID)
		next(w, r.WithContext(ctx))
	}
}

func GetUserID(r *http.Request) (int64, bool) {
	value := r.Context().Value(userIDContextKey)
	if value == nil {
		return 0, false
	}
	userID, ok := value.(int64)
	return userID, ok
}
