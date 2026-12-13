package httpapi

import (
	"log"
	"net/http"
	"strings"

	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/gwiki/internal/usecase"
	"github.com/magomedcoder/repo/pkg/httpware"
)

type GitBackend interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)

	CloneURL(r *http.Request, secure bool) string
}

func (h *Handler) gitHTTP(w http.ResponseWriter, r *http.Request) {
	if h.git == nil {
		http.Error(w, "git unavailable", http.StatusServiceUnavailable)
		return
	}

	ip := httpware.ClientIPKey(r)
	if !h.gitLimit.Allow(ip) {
		http.Error(w, h.t(r, "rate_limited"), http.StatusTooManyRequests)
		return
	}

	service := r.URL.Query().Get("service")
	isReceive := strings.Contains(r.URL.Path, "git-receive-pack") || service == "git-receive-pack"

	actor, err := h.gitActor(r)
	if err != nil {
		w.Header().Set("WWW-Authenticate", `Basic realm="GWiki git"`)
		http.Error(w, "auth required", http.StatusUnauthorized)
		return
	}

	if actor.Email == "" {
		w.Header().Set("WWW-Authenticate", `Basic realm="GWiki git"`)
		http.Error(w, "auth required", http.StatusUnauthorized)
		return
	}

	if isReceive {
		r.Header.Set("X-Remote-User", actor.Email)
	}

	h.git.ServeHTTP(w, r)

	if isReceive && r.Method == http.MethodPost {
		if err := h.afterGitPush(r); err != nil {
			log.Printf("после push: %v", err)
		}
	}
}

func (h *Handler) gitActor(r *http.Request) (usecase.Actor, error) {
	if actor := actorFrom(r); actor.Email != "" {
		return actor, nil
	}

	if token := h.sessionToken(r); token != "" {
		actor, err := h.auth.Resume(r.Context(), token, clientHint(r))
		if err == nil {
			return actor, nil
		}
	}

	user, pass, ok := r.BasicAuth()
	if !ok {
		return usecase.Actor{}, domain.ErrUnauthenticated
	}

	return h.auth.Authenticate(r.Context(), user, pass, clientIP(r))
}

func (h *Handler) afterGitPush(r *http.Request) error {
	if h.resetter != nil {
		if err := h.resetter.ResetWorktree(); err != nil {
			return err
		}
	}

	return h.wiki.Sync(r.Context())
}
