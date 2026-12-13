package httpapi

import (
	"errors"
	"log"
	"net/http"

	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/repo/pkg/httpware"
	"github.com/magomedcoder/repo/pkg/httpx"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	User      userDTO `json:"user"`
	CSRFToken string  `json:"csrf_token"`
}

func (h *Handler) me(c *httpx.Context) error {
	actor := actorFrom(c.R)
	if actor.Email == "" {
		return h.errorCode(c, http.StatusUnauthorized, "unauthorized")
	}

	return httpx.OK(c, toUser(actor))
}

func (h *Handler) login(c *httpx.Context) error {
	req, err := httpx.BindJSON[loginRequest](c)
	if err != nil {
		return h.bad(c, err)
	}

	client := clientHint(c.R)
	previous := h.sessionToken(c.R)
	if previous != "" {
		_ = h.auth.Logout(c.Ctx(), previous)
	}

	challenge, err := h.auth.BeginLogin(c.Ctx(), "", client)
	if err != nil {
		return h.fail(c, err)
	}

	issued, err := h.auth.Login(c.Ctx(), challenge.Token, challenge.CSRF, req.Email, req.Password, clientIP(c.R), client)
	if err != nil {
		status, _ := classify(err, "")
		if status != http.StatusInternalServerError && !errors.Is(err, domain.ErrCSRF) {
			log.Printf("неудачный вход с %s", clientIP(c.R))
		}

		return h.fail(c, err)
	}

	actor, err := h.auth.Resume(c.Ctx(), issued.Token, client)
	if err != nil {
		return h.fail(c, err)
	}

	h.setCookie(c.W, c.R, issued.Token, issued.ExpiresAt)
	csrf := httpware.RotateSessionCSRF(c.W, c.R, h.csrf, issued.Token)

	return httpx.OK(c, loginResponse{
		User:      toUser(actor),
		CSRFToken: csrf,
	})
}

func (h *Handler) logout(c *httpx.Context) error {
	if err := h.auth.Logout(c.Ctx(), h.sessionToken(c.R)); err != nil {
		return h.fail(c, err)
	}

	h.clearCookie(c.W, c.R)
	httpware.RotateAnonymousCSRF(c.W, c.R, h.csrf)

	return c.NoContent()
}

type passwordRequest struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm,omitzero"`
}

func (h *Handler) changePassword(c *httpx.Context) error {
	req, err := httpx.BindJSON[passwordRequest](c)
	if err != nil {
		return h.bad(c, err)
	}

	if req.PasswordConfirm != "" && req.PasswordConfirm != req.Password {
		return h.errorCode(c, http.StatusBadRequest, "password_mismatch")
	}

	actor := actorFrom(c.R)
	err = h.auth.ChangeOwnPassword(c.Ctx(), actor.ID, req.CurrentPassword, req.Password)
	if errors.Is(err, domain.ErrInvalidCredentials) {
		return h.errorCode(c, http.StatusBadRequest, "wrong_current_password")
	}

	if err != nil {
		return h.fail(c, err)
	}

	h.clearCookie(c.W, c.R)
	httpware.RotateAnonymousCSRF(c.W, c.R, h.csrf)

	return c.NoContent()
}
