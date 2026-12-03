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

type registrationServiceStub struct {
	user        domain.User
	err         error
	calls       int
	gotEmail    string
	gotPassword string
}

func (s *registrationServiceStub) Register(_ context.Context, email, password string) (domain.User, error) {
	s.calls++
	s.gotEmail = email
	s.gotPassword = password
	return s.user, s.err
}

func performRegistration(service RegistrationService, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
	NewRouterWithRegistration(func() error { return nil }, service).ServeHTTP(recorder, request)
	return recorder
}

func TestRegistrationHandlerReturnsSafeUserDTO(t *testing.T) {
	service := &registrationServiceStub{user: domain.User{
		ID: "user-123", Email: "customer@example.com",
		PasswordHash: "$argon2id$secret-hash-must-not-leak", Role: domain.RoleCustomer,
	}}
	recorder := performRegistration(service, `{"email":" customer@example.com ","password":"a-long-test-password"}`)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusCreated, recorder.Body)
	}
	body := recorder.Body.String()
	if strings.Contains(body, "PasswordHash") || strings.Contains(body, "password_hash") || strings.Contains(body, "argon2id") {
		t.Fatalf("response leaked password hash: %s", body)
	}
	for _, expected := range []string{`"id":"user-123"`, `"email":"customer@example.com"`, `"role":"customer"`} {
		if !strings.Contains(body, expected) {
			t.Errorf("response %q does not contain %s", body, expected)
		}
	}
	if service.calls != 1 || service.gotPassword != "a-long-test-password" {
		t.Fatalf("service calls/password = %d/%q", service.calls, service.gotPassword)
	}
}

func TestRegistrationHandlerRejectsMalformedAndInvalidRequests(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"malformed JSON", `{"email":`, http.StatusBadRequest},
		{"unknown field", `{"email":"a@example.com","password":"a-long-test-password","role":"admin"}`, http.StatusBadRequest},
		{"multiple JSON values", `{"email":"a@example.com","password":"a-long-test-password"} {}`, http.StatusBadRequest},
		{"missing email", `{"password":"a-long-test-password"}`, http.StatusBadRequest},
		{"short password", `{"email":"a@example.com","password":"short"}`, http.StatusBadRequest},
		{"oversized password", `{"email":"a@example.com","password":"` + strings.Repeat("x", maxRegistrationPasswordBytes+1) + `"}`, http.StatusBadRequest},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &registrationServiceStub{}
			recorder := performRegistration(service, test.body)
			if recorder.Code != test.want {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, test.want, recorder.Body)
			}
			if service.calls != 0 {
				t.Fatal("invalid request reached registration service")
			}
		})
	}
}

func TestRegistrationHandlerRejectsOversizedBody(t *testing.T) {
	body := `{"email":"a@example.com","password":"a-long-test-password","extra":"` + strings.Repeat("x", maxRegistrationBodyBytes) + `"}`
	service := &registrationServiceStub{}
	recorder := performRegistration(service, body)
	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusRequestEntityTooLarge)
	}
	if service.calls != 0 {
		t.Fatal("oversized request reached registration service")
	}
}

func TestRegistrationHandlerMapsApplicationErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"invalid email", application.ErrInvalidRegistrationEmail, http.StatusBadRequest},
		{"duplicate email", application.ErrEmailAlreadyRegistered, http.StatusConflict},
		{"internal failure", errors.New("database password leaked if returned"), http.StatusInternalServerError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := performRegistration(&registrationServiceStub{err: test.err}, `{"email":"a@example.com","password":"a-long-test-password"}`)
			if recorder.Code != test.want {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, test.want, recorder.Body)
			}
			if strings.Contains(recorder.Body.String(), "database password") {
				t.Fatal("internal error details were exposed")
			}
		})
	}
}

func TestRegistrationHandlerUnavailableWithoutService(t *testing.T) {
	recorder := performRegistration(nil, `{"email":"a@example.com","password":"a-long-test-password"}`)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}
