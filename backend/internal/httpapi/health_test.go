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
		})
	}
}
