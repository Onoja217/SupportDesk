package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoints(t *testing.T) {
	tests := []struct {
		name  string
		path  string
		check ReadyCheck
		want  int
	}{
		{name: "liveness", path: "/healthz", want: http.StatusOK},
		{name: "ready", path: "/readyz", check: func() error { return nil }, want: http.StatusOK},
		{name: "database unavailable", path: "/readyz", check: func() error { return errors.New("offline") }, want: http.StatusServiceUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			NewRouter(tt.check).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
			if requestID := rec.Header().Get(requestIDHeader); len(requestID) != 32 {
				t.Errorf("X-Request-ID length = %d, want 32", len(requestID))
			}
		})
	}
}

func TestRequestIDsAreUnique(t *testing.T) {
	router := NewRouter(nil)
	ids := map[string]bool{}
	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		id := rec.Header().Get(requestIDHeader)
		if ids[id] {
			t.Fatalf("duplicate request ID %q", id)
		}
		ids[id] = true
	}
}
