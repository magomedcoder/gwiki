package httpapi

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/magomedcoder/repo/pkg/httpware"
	"github.com/magomedcoder/repo/pkg/httpx"
)

func cookieName(secure bool) string {
	if secure {
		return "__Host-gwiki_session"
	}

	return "gwiki_session"
}

func csrfCookieName(secure bool) string {
	if secure {
		return "__Host-gwiki_csrf"
	}

	return "gwiki_csrf"
}

func (h *Handler) setCookie(w http.ResponseWriter, r *http.Request, token string, exp time.Time) {
	maxAge := max(int(time.Until(exp).Seconds()), 0)
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName,
		Value:    token,
		Path:     "/",
		Expires:  exp,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookieSecure(r),
		SameSite: http.SameSiteStrictMode,
	})
}

func (h *Handler) clearCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure(r),
		SameSite: http.SameSiteStrictMode,
	})
}

func (h *Handler) cookieSecure(r *http.Request) bool {
	return h.secure || httpware.IsHTTPS(r, httpware.DefaultTrust.Contains)
}

func (h *Handler) sessionToken(r *http.Request) string {
	c, err := r.Cookie(h.cookieName)
	if err != nil {
		return ""
	}

	return c.Value
}

func (h *Handler) csrfToken(w http.ResponseWriter, r *http.Request) {
	token := httpware.EnsureCSRFCookie(w, r, h.csrf)
	_ = (&httpx.Context{W: w, R: r}).JSON(http.StatusOK, map[string]string{"csrf_token": token})
}

func clientIP(r *http.Request) string {
	return httpware.ClientIP(r)
}

func clientHint(r *http.Request) string {
	ua := r.UserAgent()
	if len(ua) > 512 {
		ua = ua[:512]
	}

	return ua
}

func safeNext(raw string) string {
	if raw == "" || len(raw) > 2048 || strings.ContainsAny(raw, "\\\r\n\t ") {
		return "/"
	}

	if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return "/"
	}

	u, err := url.Parse(raw)
	if err != nil || u.IsAbs() || u.Host != "" || u.Scheme != "" {
		return "/"
	}

	if !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") {
		return "/"
	}

	return u.RequestURI()
}
