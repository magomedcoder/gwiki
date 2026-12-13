package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/magomedcoder/gwiki/internal/adapter/i18n"
	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/gwiki/internal/usecase"
	"github.com/magomedcoder/repo/pkg/httpx"
)

type (
	actorKey struct{}
	langKey  struct{}
)

func actorFrom(r *http.Request) usecase.Actor {
	actor, _ := r.Context().Value(actorKey{}).(usecase.Actor)
	return actor
}

func (h *Handler) resume(r *http.Request) (usecase.Actor, error) {
	token := h.sessionToken(r)
	if token == "" {
		return usecase.Actor{}, domain.ErrUnauthenticated
	}

	return h.auth.Resume(r.Context(), token, clientHint(r))
}

func (h *Handler) withActor(next httpx.Handler) httpx.Handler {
	return func(c *httpx.Context) error {
		actor, err := h.resume(c.R)
		if err != nil && !errors.Is(err, domain.ErrUnauthenticated) {
			return h.fail(c, err)
		}

		if err == nil {
			c.R = c.R.WithContext(context.WithValue(c.R.Context(), actorKey{}, actor))
		}

		return next(c)
	}
}

func (h *Handler) withActorHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, err := h.resume(r)
		if err != nil && !errors.Is(err, domain.ErrUnauthenticated) {
			http.Error(w, h.t(r, "internal"), http.StatusInternalServerError)
			return
		}

		if err == nil {
			r = r.WithContext(context.WithValue(r.Context(), actorKey{}, actor))
		}

		next.ServeHTTP(w, r)
	})
}

func (h *Handler) requireAuth(next httpx.Handler) httpx.Handler {
	return h.withActor(func(c *httpx.Context) error {
		if actorFrom(c.R).Email == "" {
			if h.sessionToken(c.R) != "" {
				h.clearCookie(c.W, c.R)
			}

			return h.errorCode(c, http.StatusUnauthorized, "unauthorized")
		}

		return next(c)
	})
}

func (h *Handler) requireAdmin(next httpx.Handler) httpx.Handler {
	return h.requireAuth(func(c *httpx.Context) error {
		if !actorFrom(c.R).Admin {
			return h.errorCode(c, http.StatusForbidden, "forbidden")
		}

		return next(c)
	})
}

func (h *Handler) lang(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie := ""
		if c, err := r.Cookie(i18n.LangCookie); err == nil {
			cookie = c.Value
		}

		lang := h.bundle.Resolve(cookie, r.Header.Get("Accept-Language"))
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), langKey{}, lang)))
	})
}

func langFrom(r *http.Request) string {
	if lang, ok := r.Context().Value(langKey{}).(string); ok && lang != "" {
		return lang
	}

	return i18n.DefaultLang
}

func (h *Handler) t(r *http.Request, key string, args ...any) string {
	return h.bundle.T(langFrom(r), key, args...)
}
