package middleware

import "net/http"

// Ordem no routes: CORS -> RequestID -> Logging -> Requisiçõs http

// Não é um middleware em si, é um wrapper do http.ResponseWriter pra pegar o status code e quantidade de bytes escritos
type responseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{ResponseWriter: w, status: http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.bytes += n
	return n, err
}

// Unwrap permite que http.ResponseController alcance o writer original (ex.: Flush)
func (rw *responseWriter) Unwrap() http.ResponseWriter {
	return rw.ResponseWriter
}
