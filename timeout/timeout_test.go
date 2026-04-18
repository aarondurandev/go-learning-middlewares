package timeout

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTimeoutMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Millisecond)
		if r.Context().Err() == nil {
			t.Fatal("request timed out")
		}
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)
	TimeoutMiddleware(3*time.Millisecond, next).ServeHTTP(rec, req)
}
