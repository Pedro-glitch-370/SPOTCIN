package middleware

import "net/http"

// Ordem no routes: CORS -> RequestID -> Logging (log precisa do ID) -> Requisições http (envolvidas pelo logging)

// O navegador, por segurança, bloqueia requisições de origens diferentes

// libera origens/métodos/headers e responde preflight (OPTIONS) com 204.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Range, X-Request-ID")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Range, Accept-Ranges, Content-Length")
		// precisa do expose-headers pro <audio> ter permissão de ler os headers acima

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}