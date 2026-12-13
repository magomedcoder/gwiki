package httpapi

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/magomedcoder/gwiki/internal/domain"
)

var noindexRoots = map[string]bool{
	"login":    true,
	"edit":     true,
	"history":  true,
	"files":    true,
	"users":    true,
	"branches": true,
	"account":  true,
}

func (h *Handler) spa(w http.ResponseWriter, r *http.Request) {
	if h.web == nil {
		http.Error(w, h.t(r, "not_found"), http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, h.t(r, "method_not_allowed"), http.StatusMethodNotAllowed)
		return
	}

	urlPath := r.URL.Path
	if h.isStaticName(urlPath) {
		if !h.staticExists(urlPath) {
			http.NotFound(w, r)
			return
		}

		h.web.ServeHTTP(w, r)
		return
	}

	if target, ok := h.canonicalRedirect(urlPath); ok {
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}

		http.Redirect(w, r, target, http.StatusMovedPermanently)
		return
	}

	if isNoindexRoute(urlPath) {
		markIndexable(w, false)
	}

	h.web.ServeHTTP(w, r)
}

func (h *Handler) isStaticName(urlPath string) bool {
	if strings.HasPrefix(urlPath, "/assets/") {
		return true
	}

	base := path.Base(urlPath)
	return strings.HasPrefix(base, "favicon") || base == "site.webmanifest" || base == "og.png" ||
		base == "apple-touch-icon.png"
}

func (h *Handler) staticExists(urlPath string) bool {
	if h.webFS == nil {
		return true
	}

	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	info, err := fs.Stat(h.webFS, name)
	return err == nil && !info.IsDir()
}

func isNoindexRoute(urlPath string) bool {
	trimmed := strings.Trim(urlPath, "/")
	root, rest, _ := strings.Cut(trimmed, "/")
	if root == "b" {
		_, after, _ := strings.Cut(rest, "/")
		root, _, _ = strings.Cut(after, "/")
	}

	return noindexRoots[root]
}

func (h *Handler) canonicalRedirect(urlPath string) (string, bool) {
	if _, _, isFiles := splitFilesPath(urlPath); isFiles {
		return "", false
	}

	branch, slug := domain.DefaultBranch, strings.Trim(urlPath, "/")
	if strings.HasPrefix(urlPath, "/b/") {
		b, s, ok := splitWikiPath(urlPath)
		if !ok {
			return "", false
		}

		branch, slug = b, s
	} else if slug != h.home {
		return "", false
	}

	if slug == h.home {
		slug = ""
	}

	target := domain.PagePath(branch, slug)
	if target == urlPath {
		return "", false
	}

	return target, true
}

func splitFilesPath(path string) (branch, rel string, ok bool) {
	path = strings.TrimSuffix(path, "/")
	if path == "/files" {
		return domain.DefaultBranch, "", true
	}

	if after, ok0 := strings.CutPrefix(path, "/files/"); ok0 {
		return domain.DefaultBranch, after, true
	}

	if after, ok0 := strings.CutPrefix(path, "/b/"); ok0 {
		name, rest, found := strings.Cut(strings.Trim(after, "/"), "/")
		if !found {
			return "", "", false
		}

		if rest == "files" {
			return name, "", true
		}

		if afterFiles, ok1 := strings.CutPrefix(rest, "files/"); ok1 {
			return name, afterFiles, true
		}
	}

	return "", "", false
}
