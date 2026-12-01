package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// Ordem no routes: CORS -> RequestID -> Logging -> Requisiçõs http

type ctxKey string

const requestIDKey ctxKey = "request_id"

// RequestID gera um X-Request-ID pra cada requisição e injeta no context
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDFromContext recupera o id (que é usado pelo Logging)
func RequestIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}