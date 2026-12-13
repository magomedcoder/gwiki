package httpapi

import (
	"cmp"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/gwiki/internal/usecase"
	"github.com/magomedcoder/repo/pkg/httpx"
)

func (h *Handler) pagePath(branch, slug string) string {
	if slug == h.home {
		return domain.PagePath(branch, "")
	}

	return domain.PagePath(branch, slug)
}

func (h *Handler) listPages(c *httpx.Context) error {
	branch, ok, err := h.openReadable(c)
	if !ok {
		return err
	}

	pages, err := h.wiki.ListPages(c.Ctx(), branch.Name)
	if err != nil {
		return h.failAs(c, err, "branch_not_found")
	}

	out := make([]pageLinkDTO, 0, len(pages))
	for _, page := range pages {
		title := page.Title
		if title == "" {
			title = domain.TitleFromSlug(page.Slug)
		}

		out = append(out, pageLinkDTO{
			Slug:      page.Slug,
			Title:     title,
			Path:      h.pagePath(branch.Name, page.Slug),
			Home:      page.Slug == h.home,
			UpdatedAt: page.UpdatedAt,
		})
	}

	slices.SortFunc(out, func(a, b pageLinkDTO) int {
		return cmp.Compare(a.Title, b.Title)
	})

	return httpx.OK(c, map[string]any{
		"branch": toBranch(branch),
		"pages":  out,
	})
}

func (h *Handler) getPage(c *httpx.Context) error {
	branch, ok, err := h.openReadable(c)
	if !ok {
		return err
	}

	slug := strings.Trim(c.Param("slug"), "/")
	if slug == "" {
		slug = h.home
	}

	view, err := h.wiki.ViewPage(c.Ctx(), branch.Name, slug)
	if errors.Is(err, domain.ErrInvalidSlug) {
		return h.errorCode(c, http.StatusNotFound, "page_not_found")
	}

	if err != nil {
		return h.failAs(c, err, "page_not_found")
	}

	actor := actorFrom(c.R)
	if view.Missing && actor.Email == "" {
		return h.errorCode(c, http.StatusNotFound, "page_not_found")
	}

	home := view.Slug == h.home
	if home && !view.Missing {
		if title := markdownTitle(view.Markdown); title != "" {
			view.Title = title
		}
	}

	path := h.pagePath(branch.Name, view.Slug)
	indexable := branch.Public && !view.Missing
	out := pageDTO{
		Branch:      toBranch(branch),
		Slug:        view.Slug,
		Title:       view.Title,
		Markdown:    view.Markdown,
		Description: view.Description,
		Missing:     view.Missing,
		Home:        home,
		Indexable:   indexable,
		Path:        path,
		UpdatedAt:   view.UpdatedAt,
	}
	if indexable {
		out.Canonical = h.absolute(c.R, path)
	}

	return httpx.OK(c, out)
}

func (h *Handler) history(c *httpx.Context) error {
	branch, ok, err := h.openReadable(c)
	if !ok {
		return err
	}

	slug := strings.TrimSpace(c.Query("slug"))
	if slug == "" {
		slug = h.home
	}

	view, err := h.wiki.ViewPage(c.Ctx(), branch.Name, slug)
	if errors.Is(err, domain.ErrInvalidSlug) {
		return h.errorCode(c, http.StatusNotFound, "page_not_found")
	}

	if err != nil {
		return h.failAs(c, err, "page_not_found")
	}

	if view.Missing {
		return h.errorCode(c, http.StatusNotFound, "page_not_found")
	}

	revisions := make([]revisionDTO, 0, len(view.Revisions))
	for _, rev := range view.Revisions {
		revisions = append(revisions, revisionDTO{
			Hash:      rev.Hash,
			Message:   rev.Message,
			Author:    rev.Author,
			CreatedAt: rev.CreatedAt,
		})
	}

	return httpx.OK(c, map[string]any{
		"branch":    toBranch(branch),
		"slug":      view.Slug,
		"title":     domain.TitleFromSlug(view.Slug),
		"path":      h.pagePath(branch.Name, view.Slug),
		"revisions": revisions,
	})
}

func (h *Handler) editForm(c *httpx.Context) error {
	branch, ok, err := h.openBranch(c)
	if !ok {
		return err
	}

	form, err := h.wiki.EditForm(c.Ctx(), branch.Name, c.Query("slug"))
	if err != nil {
		return h.failAs(c, err, "branch_not_found")
	}

	return httpx.OK(c, map[string]any{
		"branch":  toBranch(branch),
		"slug":    form.Slug,
		"content": form.Content,
		"is_new":  form.IsNew,
	})
}

type savePageRequest struct {
	Content string `json:"content"`
}

func (h *Handler) savePage(c *httpx.Context) error {
	branch, ok, err := h.openBranch(c)
	if !ok {
		return err
	}

	req, err := httpx.BindJSON[savePageRequest](c)
	if err != nil {
		return h.bad(c, err)
	}

	slug := strings.Trim(c.Param("slug"), "/")
	if slug == "" {
		slug = h.home
	}

	saved, err := h.wiki.SavePage(c.Ctx(), branch.Name, slug, req.Content, h.sessionToken(c.R))
	if err != nil && !errors.Is(err, usecase.ErrIndexSync) {
		return h.failAs(c, err, "branch_not_found")
	}

	if err != nil {
		log.Printf("синхронизация индекса: %v", err)
	}

	return httpx.OK(c, map[string]any{
		"slug": saved,
		"path": h.pagePath(branch.Name, saved),
	})
}

type previewRequest struct {
	Content string `json:"content"`
	Branch  string `json:"branch,omitzero"`
}
