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

const maxLoginBodyBytes = 4096

type LoginService interface {
	Login(ctx context.Context, email, password string) (application.LoginResult, error)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	User        registrationResponse `json:"user"`
	AccessToken string               `json:"access_token"`
	TokenType   string               `json:"token_type"`
	ExpiresIn   int                  `json:"expires_in"`
}

func newLoginHandler(service LoginService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if service == nil {
			writeAPIError(c, http.StatusServiceUnavailable, "login_unavailable", "login is temporarily unavailable")
			return
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxLoginBodyBytes)
		decoder := json.NewDecoder(c.Request.Body)
		decoder.DisallowUnknownFields()
		var request loginRequest
		if err := decoder.Decode(&request); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				writeAPIError(c, http.StatusRequestEntityTooLarge, "request_too_large", "request body is too large")
			} else {
				writeAPIError(c, http.StatusBadRequest, "invalid_request", "request body must contain valid login JSON")
			}
			return
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeAPIError(c, http.StatusBadRequest, "invalid_request", "request body must contain one JSON object")
			return
		}

		request.Email = strings.TrimSpace(request.Email)
		if request.Email == "" || len(request.Email) > 254 || request.Password == "" || len(request.Password) > 1024 {
			writeAPIError(c, http.StatusBadRequest, "invalid_credentials_format", "email and password are required")
			return
		}

		result, err := service.Login(c.Request.Context(), request.Email, request.Password)
		if err != nil {
			if errors.Is(err, application.ErrInvalidCredentials) {
				writeAPIError(c, http.StatusUnauthorized, "invalid_credentials", "email or password is incorrect")
			} else {
				writeAPIError(c, http.StatusInternalServerError, "login_failed", "could not complete login")
			}
			return
		}

		c.JSON(http.StatusOK, loginResponse{
			User: registrationResponse{
				ID:    domain.ID(result.User.ID),
				Email: result.User.Email,
				Role:  result.User.Role,
			},
			AccessToken: result.AccessToken,
			TokenType:   "Bearer",
			ExpiresIn:   900,
		})
	}
}
