package httpapi

import (
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/gwiki/internal/usecase"
	"github.com/magomedcoder/repo/pkg/httpx"
)

const fileFormMemory = domain.MaxFileBytes + 64<<10

func (h *Handler) browseFiles(c *httpx.Context) error {
	branch, ok, err := h.openReadable(c)
	if !ok {
		return err
	}

	actor := actorFrom(c.R)
	view, err := h.wiki.BrowseFiles(c.Ctx(), branch.Name, c.Query("path"), actor.Email != "")
	if err != nil {
		return h.failAs(c, err, "file_not_found")
	}

	out := toFiles(view)
	if !view.IsDir {
		out.RawURL = "/api/branches/" + branch.Name + "/files/raw?path=" + escapeQuery(view.Path)
	}

	if h.git != nil {
		out.CloneURL = h.git.CloneURL(c.R, h.cookieSecure(c.R))
	}

	return httpx.OK(c, out)
}

func (h *Handler) listFolders(c *httpx.Context) error {
	branch, ok, err := h.openReadable(c)
	if !ok {
		return err
	}

	folders, err := h.wiki.ListFolders(c.Ctx(), branch.Name)
	if err != nil {
		return h.failAs(c, err, "branch_not_found")
	}

	return httpx.OK(c, map[string]any{"folders": folders})
}

type createFileRequest struct {
	Folder  string `json:"folder"`
	Name    string `json:"name"`
	Dir     bool   `json:"dir"`
	Content string `json:"content"`
}

func (h *Handler) mutateFiles(c *httpx.Context) error {
	branch, ok, err := h.openBranch(c)
	if !ok {
		return err
	}

	actor := actorFrom(c.R)
	if strings.HasPrefix(c.R.Header.Get("Content-Type"), "multipart/form-data") {
		return h.uploadFile(c, branch.Name, actor)
	}

	req, err := httpx.BindJSON[createFileRequest](c)
	if err != nil {
		return h.bad(c, err)
	}

	target, err := domain.JoinRepoPath(req.Folder, strings.TrimSpace(req.Name))
	if err != nil || target == "" {
		return h.errorCode(c, http.StatusBadRequest, "invalid_path")
	}

	if err := h.wiki.CreateFile(c.Ctx(), branch.Name, target, []byte(req.Content), req.Dir, actor); err != nil {
		return h.failAs(c, err, "file_not_found")
	}

	return httpx.Created(c, map[string]string{"path": target})
}

func (h *Handler) uploadFile(c *httpx.Context, branch string, actor usecase.Actor) error {
	if err := c.R.ParseMultipartForm(fileFormMemory); err != nil {
		return h.bad(c, err)
	}

	file, header, err := c.R.FormFile("file")
	if err != nil {
		return h.errorCode(c, http.StatusBadRequest, "file_missing")
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, domain.MaxFileBytes+1))
	if err != nil {
		return h.errorCode(c, http.StatusBadRequest, "read_file")
	}

	if len(data) > domain.MaxFileBytes {
		return h.errorCode(c, http.StatusRequestEntityTooLarge, "file_too_large")
	}

	name := strings.TrimSpace(c.R.FormValue("name"))
	if name == "" && header != nil {
		name = header.Filename
	}

	folder := strings.TrimSpace(c.R.FormValue("folder"))
	overwrite := truthy(c.R.FormValue("overwrite"))
	entry, err := h.wiki.UploadFile(c.Ctx(), branch, folder, name, data, overwrite, actor)
	if err != nil {
		return h.failAs(c, err, "file_not_found")
	}

	return httpx.Created(c, map[string]string{"path": entry.Path})
}

type moveFileRequest struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func (h *Handler) moveFile(c *httpx.Context) error {
	branch, ok, err := h.openBranch(c)
	if !ok {
		return err
	}

	req, err := httpx.BindJSON[moveFileRequest](c)
	if err != nil {
		return h.bad(c, err)
	}

	from, to := strings.TrimSpace(req.From), strings.TrimSpace(req.To)
	if err := h.wiki.MoveFilePath(c.Ctx(), branch.Name, from, to, actorFrom(c.R)); err != nil {
		return h.failAs(c, err, "file_not_found")
	}

	return httpx.OK(c, map[string]string{"path": strings.Trim(to, "/")})
}

func (h *Handler) deleteFile(c *httpx.Context) error {
	branch, ok, err := h.openBranch(c)
	if !ok {
		return err
	}

	path := strings.TrimSpace(c.Query("path"))
	if path == "" {
		return h.errorCode(c, http.StatusBadRequest, "invalid_path")
	}

	if err := h.wiki.DeleteFilePath(c.Ctx(), branch.Name, path, actorFrom(c.R)); err != nil {
		return h.failAs(c, err, "file_not_found")
	}

	return c.NoContent()
}

func (h *Handler) rawFile(c *httpx.Context) error {
	branch, ok, err := h.openReadable(c)
	if !ok {
		return err
	}

	rel := c.Query("path")
	data, contentType, err := h.wiki.ReadFileBytes(c.Ctx(), branch.Name, rel)
	if err != nil {
		return h.failAs(c, err, "file_not_found")
	}

	header := c.W.Header()
	header.Set("Content-Type", rawContentType(contentType))
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Security-Policy", "default-src 'none'; img-src 'self' data:; media-src 'self'; style-src 'unsafe-inline'; sandbox")
	header.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": domain.BaseName(rel)}))
	c.W.WriteHeader(http.StatusOK)
	if c.R.Method != http.MethodHead {
		_, _ = c.W.Write(data)
	}

	return nil
}

func rawContentType(contentType string) string {
	base, _, _ := strings.Cut(contentType, ";")
	switch strings.ToLower(strings.TrimSpace(base)) {
	case "text/html", "application/xhtml+xml", "text/javascript", "application/javascript":
		return "text/plain; charset=utf-8"
	default:
		return contentType
	}
}

func truthy(v string) bool {
	return v == "1" || v == "true"
}
