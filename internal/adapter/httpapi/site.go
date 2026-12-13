package httpapi

import (
	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/repo/pkg/httpx"
)

type languageDTO struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

type siteDTO struct {
	Name          string        `json:"name"`
	DefaultBranch string        `json:"default_branch"`
	Home          string        `json:"home"`
	DefaultLang   string        `json:"default_lang"`
	Languages     []languageDTO `json:"languages"`
	PublicURL     string        `json:"public_url,omitzero"`
	GitEnabled    bool          `json:"git_enabled"`
	MaxUpload     int           `json:"max_upload_bytes"`
}

func (h *Handler) site(c *httpx.Context) error {
	langs := h.bundle.Languages()
	out := siteDTO{
		Name:          h.siteName,
		DefaultBranch: domain.DefaultBranch,
		Home:          h.home,
		DefaultLang:   h.bundle.Default(),
		Languages:     make([]languageDTO, 0, len(langs)),
		PublicURL:     h.publicURL,
		GitEnabled:    h.git != nil,
		MaxUpload:     domain.MaxFileBytes,
	}

	for _, l := range langs {
		out.Languages = append(out.Languages, languageDTO{Code: l.Code, Label: l.Label})
	}

	return httpx.OK(c, out)
}
