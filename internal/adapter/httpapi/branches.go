package httpapi

import (
	"net/http"

	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/repo/pkg/httpx"
)

func (h *Handler) listBranches(c *httpx.Context) error {
	authed := actorFrom(c.R).Email != ""
	branches, err := h.wiki.VisibleBranches(c.Ctx(), authed)
	if err != nil {
		return h.fail(c, err)
	}

	out := make([]branchDTO, 0, len(branches))
	for _, b := range branches {
		out = append(out, toBranch(b))
	}

	return httpx.OK(c, map[string]any{"branches": out})
}

type createBranchRequest struct {
	Name   string `json:"name"`
	Public bool   `json:"public"`
}

func (h *Handler) createBranch(c *httpx.Context) error {
	req, err := httpx.BindJSON[createBranchRequest](c)
	if err != nil {
		return h.bad(c, err)
	}

	branch, err := h.wiki.CreateBranch(c.Ctx(), req.Name, req.Public)
	if err != nil {
		return h.failAs(c, err, "branch_missing")
	}

	return httpx.Created(c, toBranch(branch))
}

type updateBranchRequest struct {
	Public *bool `json:"public"`
}

func (h *Handler) updateBranch(c *httpx.Context) error {
	req, err := httpx.BindJSON[updateBranchRequest](c)
	if err != nil || req.Public == nil {
		return h.errorCode(c, http.StatusBadRequest, "bad_request")
	}

	name := c.Param("name")
	if err := h.wiki.SetBranchPublic(c.Ctx(), name, *req.Public); err != nil {
		return h.failAs(c, err, "branch_missing")
	}

	branch, err := h.wiki.OpenBranch(c.Ctx(), name)
	if err != nil {
		return h.failAs(c, err, "branch_missing")
	}

	return httpx.OK(c, toBranch(branch))
}

func (h *Handler) deleteBranch(c *httpx.Context) error {
	if err := h.wiki.DeleteBranch(c.Ctx(), c.Param("name")); err != nil {
		return h.failAs(c, err, "branch_missing")
	}

	return c.NoContent()
}

func (h *Handler) openBranch(c *httpx.Context) (domain.Branch, bool, error) {
	branch, err := h.wiki.OpenBranch(c.Ctx(), c.Param("branch"))
	if err != nil {
		return domain.Branch{}, false, h.failAs(c, normalizeBranchErr(err), "branch_not_found")
	}

	return branch, true, nil
}

func normalizeBranchErr(err error) error {
	if isInvalidBranch(err) {
		return domain.ErrNotFound
	}

	return err
}

func (h *Handler) openReadable(c *httpx.Context) (domain.Branch, bool, error) {
	branch, ok, err := h.openBranch(c)
	if !ok {
		return branch, false, err
	}

	if !branch.Public && actorFrom(c.R).Email == "" {
		return branch, false, h.errorCode(c, http.StatusUnauthorized, "unauthorized")
	}

	return branch, true, nil
}
