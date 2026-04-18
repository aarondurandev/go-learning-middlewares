package timeout

import (
	"context"
	"net/http"
	"time"
)

// TimeoutMiddleware cancels the request context after the specified duration.
func TimeoutMiddleware(duration time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), duration)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
