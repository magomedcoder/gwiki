package httpapi

import (
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/repo/pkg/httpx"
)

func escapeQuery(v string) string {
	return url.QueryEscape(v)
}

func mediaBranch(c *httpx.Context) string {
	if name := strings.TrimSpace(c.Query("branch")); name != "" {
		return name
	}

	if c.R.MultipartForm != nil {
		if v := c.R.MultipartForm.Value["branch"]; len(v) > 0 && strings.TrimSpace(v[0]) != "" {
			return strings.TrimSpace(v[0])
		}
	}

	return domain.DefaultBranch
}

func (h *Handler) serveMedia(w http.ResponseWriter, r *http.Request) {
	rel := domain.MediaDir + "/" + r.PathValue("rest")
	branch, err := h.wiki.OpenBranch(r.Context(), r.PathValue("branch"))
	if errors.Is(err, domain.ErrInvalidBranch) || errors.Is(err, domain.ErrNotFound) {
		http.Error(w, h.t(r, "not_found"), http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("медиа ветка: %v", err)
		http.Error(w, h.t(r, "open_file"), http.StatusInternalServerError)
		return
	}

	actor := actorFrom(r)
	if !branch.Public && actor.Email == "" {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		http.Error(w, h.t(r, "unauthorized"), http.StatusUnauthorized)
		return
	}

	draft := ""
	if actor.Email != "" {
		draft = h.sessionToken(r)
	}

	data, contentType, err := h.wiki.ReadMedia(r.Context(), draft, branch.Name, rel)
	if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrInvalidMediaPath) {
		http.Error(w, h.t(r, "not_found"), http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("медиа: %v", err)
		http.Error(w, h.t(r, "open_file"), http.StatusInternalServerError)
		return
	}

	markIndexable(w, branch.Public)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if contentType == "image/svg+xml" {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
		w.Header().Set("Content-Disposition", "inline")
	}

	w.Header().Set("Cache-Control", "private, max-age=60")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}

func (h *Handler) listMedia(c *httpx.Context) error {
	items, err := h.wiki.ListMedia(c.Ctx(), h.sessionToken(c.R), mediaBranch(c))
	if err != nil {
		return h.failAs(c, normalizeBranchErr(err), "branch_not_found")
	}

	out := make([]mediaItemDTO, 0, len(items))
	for _, item := range items {
		out = append(out, toMedia(item))
	}

	return httpx.OK(c, map[string]any{"items": out})
}

func (h *Handler) uploadMedia(c *httpx.Context) error {
	if err := c.R.ParseMultipartForm(mediaFormMemory); err != nil {
		return h.bad(c, err)
	}

	file, header, err := c.R.FormFile("file")
	if err != nil {
		return h.errorCode(c, http.StatusBadRequest, "file_missing")
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, domain.MaxMediaBytes+1))
	if err != nil {
		return h.errorCode(c, http.StatusBadRequest, "read_file")
	}

	if len(data) > domain.MaxMediaBytes {
		return h.errorCode(c, http.StatusRequestEntityTooLarge, "file_too_large")
	}

	folder := strings.TrimSpace(c.R.FormValue("folder"))
	name := strings.TrimSpace(c.R.FormValue("name"))
	if name == "" && header != nil {
		name = header.Filename
	}

	overwrite := truthy(c.R.FormValue("overwrite"))
	item, err := h.wiki.StageMedia(c.Ctx(), h.sessionToken(c.R), mediaBranch(c), folder, name, data, overwrite)
	if err != nil {
		return h.failAs(c, normalizeBranchErr(err), "branch_not_found")
	}

	return httpx.Created(c, toMedia(item))
}

func (h *Handler) deleteMedia(c *httpx.Context) error {
	path := strings.TrimSpace(c.Query("path"))
	err := h.wiki.DeleteMedia(c.Ctx(), h.sessionToken(c.R), mediaBranch(c), path)
	if err != nil {
		return h.failAs(c, normalizeBranchErr(err), "file_not_found")
	}

	return c.NoContent()
}

const mediaFormMemory = domain.MaxMediaBytes + 64<<10
