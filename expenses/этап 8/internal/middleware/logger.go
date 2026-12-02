package middleware

import (
	"log"
	"net/http"
	"time"
)

type ResponseWriterInterceptor struct {
	http.ResponseWriter
	statusCode int
}

func (w *ResponseWriterInterceptor) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		interceptor := &ResponseWriterInterceptor{ResponseWriter: w, statusCode: http.StatusOK}
		
		next.ServeHTTP(interceptor, r)
		
		log.Printf("%s %s %d %v", r.Method, r.URL.Path, interceptor.statusCode, time.Since(start))
	})
}