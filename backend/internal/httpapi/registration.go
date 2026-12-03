package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Onoja217/SupportDesk/backend/internal/application"
	"github.com/Onoja217/SupportDesk/backend/internal/domain"
)

const (
	maxRegistrationBodyBytes	     = 4096
	minRegistrationPasswordBytes = 12
	maxRegistrationPasswordBytes = 1024
)

// RegistrationService is the application boundary required by the public HTTP endpoint.
type RegistrationService interface {
	Register(ctx context.Context, email, password string) (domain.User, error)
}

type registrationRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registrationResponse struct {
	ID    domain.ID       `json:"id"`
	Email string          `json:"email"`
	Role  domain.UserRole `json:"role"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func newRegistrationHandler(service RegistrationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if service == nil {
			writeAPIError(c, http.StatusServiceUnavailable, "registration_unavailable", "registration is temporarily unavailable")
			return
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRegistrationBodyBytes)
		decoder := json.NewDecoder(c.Request.Body)
		decoder.DisallowUnknownFields()

		var request registrationRequest
		if err := decoder.Decode(&request); err != nil {
			var maxBytesError *http.MaxBytesError
			if errors.As(err, &maxBytesError) {
				writeAPIError(c, http.StatusRequestEntityTooLarge, "request_too_large", "request body is too large")
				return
			}
			writeAPIError(c, http.StatusBadRequest, "invalid_request", "request body must contain valid registration JSON")
			return
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeAPIError(c, http.StatusBadRequest, "invalid_request", "request body must contain one JSON object")
			return
		}

		request.Email = strings.TrimSpace(request.Email)
		if request.Email == "" {
			writeAPIError(c, http.StatusBadRequest, "invalid_email", "a valid email address is required")
			return
		}
		if len(request.Password) < minRegistrationPasswordBytes || len(request.Password) > maxRegistrationPasswordBytes {
			writeAPIError(c, http.StatusBadRequest, "invalid_password", "password must be between 12 and 1024 bytes")
			return
		}

		user, err := service.Register(c.Request.Context(), request.Email, request.Password)
		if err != nil {
			switch {
			case errors.Is(err, application.ErrInvalidRegistrationEmail):
				writeAPIError(c, http.StatusBadRequest, "invalid_email", "a valid email address is required")
			case errors.Is(err, application.ErrEmailAlreadyRegistered):
				writeAPIError(c, http.StatusConflict, "email_already_registered", "an account with this email already exists")
			default:
				writeAPIError(c, http.StatusInternalServerError, "registration_failed", "could not complete registration")
			}
			return
		}

		c.JSON(http.StatusCreated, registrationResponse{
			ID:    user.ID,
			Email: user.Email,
			Role:  user.Role,
		})
	}
}

func writeAPIError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": apiError{Code: code, Message: message}})
}
