package requestid

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestIDMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if GetRequestID(r.Context()) == "" {
			t.Error("expected request ID, got empty string")
		}
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)
	RequestIDMiddleware(next).ServeHTTP(rec, req)
}

func TestRequestIDMiddlewareUnique(t *testing.T) {
	var id1, id2 string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id1 == "" {
			id1 = GetRequestID(r.Context())
		} else {
			id2 = GetRequestID(r.Context())
		}
	})
	handler := RequestIDMiddleware(next)
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/test", nil))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/test", nil))
	if id1 == id2 {
		t.Errorf("expected unique IDs, got %s twice", id1)
	}
}
