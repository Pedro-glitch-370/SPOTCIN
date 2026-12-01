package middleware

import (
	"context"
	"net/http"
	"strings"

	"SPOTCIN/backend/internal/services"
)

// Ordem no routes: CORS -> RequestID -> Logging -> Requisiçõs http

type userIDKey string

const UserIDKey userIDKey = "user_id"

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization") // lê o Authorization: Bearer <token> do header
		if !strings.HasPrefix(header, "Bearer ") {
			http.Error(w, "token ausente", http.StatusUnauthorized)
			return // se não tem header, cai aqui
		}
		userID, err := services.ParseToken(strings.TrimPrefix(header, "Bearer ")) // valida o token e extrai o user_id
		if err != nil {
			http.Error(w, "token inválido", http.StatusUnauthorized)
			return // se inválido, cai aqui
		}
		ctx := context.WithValue(r.Context(), UserIDKey, userID) // injeta o id no contexto
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(UserIDKey).(string); ok {
		return v
	}
	return ""
}