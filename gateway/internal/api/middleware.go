package api

import (
	"log"
	"net/http"
	"time"
)

// LoggerMiddleware логирует метод, путь и длительность обработки.
func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		dur := time.Since(start)
		log.Printf("[INFO] %s %s (%s)\n", r.Method, r.URL.Path, dur)
	})
}
