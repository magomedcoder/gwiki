package httpapi

import (
	"github.com/magomedcoder/gwiki/internal/adapter/markdown"
	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/repo/pkg/httpx"
)

func (h *Handler) preview(c *httpx.Context) error {
	req, err := httpx.BindJSON[previewRequest](c)
	if err != nil {
		return h.bad(c, err)
	}

	branch := domain.DefaultBranch
	if req.Branch != "" {
		if name, err := domain.NormalizeBranch(req.Branch); err == nil {
			branch = name
		}
	}

	body, headings := markdown.Document([]byte(req.Content), branch)
	type headingDTO struct {
		Level int    `json:"level"`
		ID    string `json:"id"`
		Text  string `json:"text"`
	}

	hs := make([]headingDTO, 0, len(headings))
	for _, item := range headings {
		hs = append(hs, headingDTO{Level: item.Level, ID: item.ID, Text: item.Text})
	}

	return httpx.OK(c, map[string]any{
		"html":     body,
		"headings": hs,
	})
}
