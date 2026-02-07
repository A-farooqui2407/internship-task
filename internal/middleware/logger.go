package middleware

import (
	"log"
	"net/http"
	"time"
)

// responseWriter wraps http.ResponseWriter to capture status code and bytes written.
type responseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *responseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *responseWriter) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return n, err
}

// Logger logs each request: method, path, status, duration, and response size.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrap := &responseWriter{ResponseWriter: w, status: 0}
		next.ServeHTTP(wrap, r)
		if wrap.status == 0 {
			wrap.status = http.StatusOK
		}
		log.Printf("%s %s %d %s %d",
			r.Method,
			r.URL.Path,
			wrap.status,
			time.Since(start).Round(time.Millisecond),
			wrap.bytes,
		)
	})
}
