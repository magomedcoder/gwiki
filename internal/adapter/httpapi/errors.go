package httpapi

import (
	"errors"
	"log"
	"net/http"

	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/repo/pkg/httpx"
)

func (h *Handler) errorCode(c *httpx.Context, status int, code string) error {
	if status == http.StatusTooManyRequests {
		c.W.Header().Set("Retry-After", "900")
	}

	return c.JSON(status, httpx.ErrorResponse{
		Error: h.t(c.R, code),
		Code:  code,
	})
}

func classify(err error, notFound string) (int, string) {
	var tooLarge *http.MaxBytesError

	switch {
	case errors.As(err, &tooLarge):
		return http.StatusRequestEntityTooLarge, "payload_too_large"
	case errors.Is(err, domain.ErrUnauthenticated):
		return http.StatusUnauthorized, "unauthorized"
	case errors.Is(err, domain.ErrInvalidCredentials):
		return http.StatusUnauthorized, "invalid_credentials"
	case errors.Is(err, domain.ErrTooManyAttempts):
		return http.StatusTooManyRequests, "too_many_attempts"
	case errors.Is(err, domain.ErrBlocked):
		return http.StatusForbidden, "blocked"
	case errors.Is(err, domain.ErrCSRF):
		return http.StatusBadRequest, "csrf"
	case errors.Is(err, domain.ErrInvalidName):
		return http.StatusBadRequest, "invalid_name"
	case errors.Is(err, domain.ErrInvalidEmail):
		return http.StatusBadRequest, "invalid_email"
	case errors.Is(err, domain.ErrWeakPassword):
		return http.StatusBadRequest, "weak_password"
	case errors.Is(err, domain.ErrEmailTaken):
		return http.StatusConflict, "email_taken"
	case errors.Is(err, domain.ErrLastAdmin):
		return http.StatusConflict, "last_admin"
	case errors.Is(err, domain.ErrSelfAction):
		return http.StatusConflict, "self_action"
	case errors.Is(err, domain.ErrInvalidBranch):
		return http.StatusBadRequest, "invalid_branch"
	case errors.Is(err, domain.ErrBranchTaken):
		return http.StatusConflict, "branch_taken"
	case errors.Is(err, domain.ErrDefaultBranch):
		return http.StatusConflict, "default_branch"
	case errors.Is(err, domain.ErrInvalidSlug):
		return http.StatusBadRequest, "invalid_slug"
	case errors.Is(err, domain.ErrPathExists), errors.Is(err, domain.ErrMediaExists):
		return http.StatusConflict, "path_exists"
	case errors.Is(err, domain.ErrFileTooLarge), errors.Is(err, domain.ErrMediaTooLarge):
		return http.StatusRequestEntityTooLarge, "file_too_large"
	case errors.Is(err, domain.ErrInvalidPath), errors.Is(err, domain.ErrInvalidMediaPath),
		errors.Is(err, domain.ErrIsDirectory), errors.Is(err, domain.ErrNotDirectory):
		return http.StatusBadRequest, "invalid_path"
	case errors.Is(err, domain.ErrNotFound):
		if notFound == "" {
			notFound = "not_found"
		}
		return http.StatusNotFound, notFound
	default:
		return http.StatusInternalServerError, "internal"
	}
}

func (h *Handler) fail(c *httpx.Context, err error) error {
	return h.failAs(c, err, "")
}

func (h *Handler) failAs(c *httpx.Context, err error, notFound string) error {
	status, code := classify(err, notFound)
	if status == http.StatusInternalServerError {
		log.Printf("%s %s: %v", c.R.Method, c.R.URL.Path, err)
	}

	return h.errorCode(c, status, code)
}

func (h *Handler) bad(c *httpx.Context, err error) error {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return h.errorCode(c, http.StatusRequestEntityTooLarge, "payload_too_large")
	}

	return h.errorCode(c, http.StatusBadRequest, "bad_request")
}

func isInvalidBranch(err error) bool {
	return errors.Is(err, domain.ErrInvalidBranch)
}
