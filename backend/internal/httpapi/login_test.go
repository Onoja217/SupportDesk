package httpapi

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Onoja217/SupportDesk/backend/internal/application"
	"github.com/Onoja217/SupportDesk/backend/internal/domain"
)

type loginServiceStub struct {
	result application.LoginResult
	err    error
	calls  int
}

func (s *loginServiceStub) Login(_ context.Context, _, _ string) (application.LoginResult, error) {
	s.calls++
	return s.result, s.err
}

func performLogin(service LoginService, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(body))
	NewRouterWithAuth(func() error { return nil }, nil, service).ServeHTTP(recorder, request)
	return recorder
}

func TestLoginHandlerReturnsSafeUserDTOAndBearerToken(t *testing.T) {
	service := &loginServiceStub{result: application.LoginResult{
		User:        domain.User{ID: "user-123", Email: "customer@example.com", PasswordHash: "$argon2id$must-not-leak", Role: domain.RoleCustomer},
		AccessToken: "signed-token",
	}}
	recorder := performLogin(service, `{"email":"customer@example.com","password":"correct-password"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body)
	}
	body := recorder.Body.String()
	for _, expected := range []string{`"id":"user-123"`, `"email":"customer@example.com"`, `"access_token":"signed-token"`, `"token_type":"Bearer"`, `"expires_in":900`} {
		if !strings.Contains(body, expected) {
			t.Errorf("response %q does not contain %s", body, expected)
		}
	}
	for _, forbidden := range []string{"PasswordHash", "password_hash", "argon2id", "correct-password"} {
		if strings.Contains(body, forbidden) {
			t.Errorf("response leaked %q: %s", forbidden, body)
		}
	}
	if service.calls != 1 {
		t.Fatalf("service calls = %d, want 1", service.calls)
	}
}

func TestLoginHandlerUsesGenericUnauthorizedResponse(t *testing.T) {
	unknown := performLogin(&loginServiceStub{err: application.ErrInvalidCredentials}, `{"email":"missing@example.com","password":"wrong-password"}`)
	wrong := performLogin(&loginServiceStub{err: application.ErrInvalidCredentials}, `{"email":"known@example.com","password":"wrong-password"}`)
	if unknown.Code != http.StatusUnauthorized || wrong.Code != http.StatusUnauthorized {
		t.Fatalf("statuses differ: unknown=%d wrong=%d", unknown.Code, wrong.Code)
	}
	if unknown.Body.String() != wrong.Body.String() {
		t.Fatalf("credential responses differ: unknown=%s wrong=%s", unknown.Body, wrong.Body)
	}
}

func TestLoginHandlerRejectsInvalidJSONAndOversizedBody(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"malformed JSON", `{"email":`, http.StatusBadRequest},
		{"unknown field", `{"email":"a@example.com","password":"long-password","role":"admin"}`, http.StatusBadRequest},
		{"trailing JSON", `{"email":"a@example.com","password":"long-password"} {}`, http.StatusBadRequest},
		{"missing password", `{"email":"a@example.com"}`, http.StatusBadRequest},
		{"duplicate email", `{"email":"first@example.com","email":"second@example.com","password":"long-password"}`, http.StatusBadRequest},
		{"case-variant email", `{"email":"first@example.com","EMAIL":"second@example.com","password":"long-password"}`, http.StatusBadRequest},
		{"case-variant password", `{"email":"a@example.com","password":"first-password","PASSWORD":"second-password"}`, http.StatusBadRequest},
		{"oversized body", `{"email":"a@example.com","password":"` + strings.Repeat("x", maxLoginBodyBytes) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &loginServiceStub{}
			recorder := performLogin(service, test.body)
			if recorder.Code != test.want {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, test.want, recorder.Body)
			}
			if service.calls != 0 {
				t.Fatal("invalid request reached login service")
			}
		})
	}
}

func TestLoginHandlerUnavailableAndInternalErrorsAreSafe(t *testing.T) {
	unavailable := performLogin(nil, `{}`)
	if unavailable.Code != http.StatusServiceUnavailable {
		t.Fatalf("nil service status = %d, want %d", unavailable.Code, http.StatusServiceUnavailable)
	}
	failed := performLogin(&loginServiceStub{err: errors.New("database credentials must not leak")}, `{"email":"a@example.com","password":"long-password"}`)
	if failed.Code != http.StatusInternalServerError {
		t.Fatalf("internal error status = %d, want %d", failed.Code, http.StatusInternalServerError)
	}
	if strings.Contains(failed.Body.String(), "database credentials") {
		t.Fatalf("internal error leaked details: %s", failed.Body)
	}
}
