package recovery

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecoveryMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("something went wrong")
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)
	RecoveryMiddleware(next).ServeHTTP(rec, req)
	if rec.Code != 500 {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
