package httpapi

import (
	"time"

	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/gwiki/internal/usecase"
)

type userDTO struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Admin bool   `json:"admin"`
}

func toUser(a usecase.Actor) userDTO {
	return userDTO{
		Email: a.Email,
		Name:  a.Name,
		Admin: a.Admin,
	}
}

type managedUserDTO struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Admin     bool   `json:"admin"`
	Blocked   bool   `json:"blocked"`
	Self      bool   `json:"self"`
}

type branchDTO struct {
	Name      string    `json:"name"`
	Public    bool      `json:"public"`
	Path      string    `json:"path"`
	CreatedAt time.Time `json:"created_at,omitzero"`
}

func toBranch(b domain.Branch) branchDTO {
	return branchDTO{
		Name:      b.Name,
		Public:    b.Public,
		Path:      domain.PagePath(b.Name, ""),
		CreatedAt: b.CreatedAt,
	}
}

type pageLinkDTO struct {
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Path      string    `json:"path"`
	Home      bool      `json:"home"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

type revisionDTO struct {
	Hash      string    `json:"hash"`
	Message   string    `json:"message"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at,omitzero"`
}

type pageDTO struct {
	Branch      branchDTO `json:"branch"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Markdown    string    `json:"markdown"`
	Description string    `json:"description"`
	Missing     bool      `json:"missing"`
	Home        bool      `json:"home"`
	Indexable   bool      `json:"indexable"`
	Path        string    `json:"path"`
	Canonical   string    `json:"canonical,omitzero"`
	UpdatedAt   time.Time `json:"updated_at,omitzero"`
}

type mediaItemDTO struct {
	Path   string `json:"path"`
	URL    string `json:"url"`
	Ref    string `json:"ref"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Staged bool   `json:"staged"`
	Image  bool   `json:"image"`
}

func toMedia(item usecase.MediaItem) mediaItemDTO {
	return mediaItemDTO{
		Path:   item.Path,
		URL:    item.URL,
		Ref:    item.Ref,
		Name:   item.Name,
		Size:   item.Size,
		Staged: item.Staged,
		Image:  item.Image,
	}
}

type fileEntryDTO struct {
	Name     string           `json:"name"`
	Path     string           `json:"path"`
	Kind     domain.EntryKind `json:"kind"`
	Size     int64            `json:"size"`
	SizeText string           `json:"size_text"`
	Icon     string           `json:"icon"`
	Updated  time.Time        `json:"updated,omitzero"`
	PageSlug string           `json:"page_slug,omitzero"`
}

type crumbDTO struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type filesDTO struct {
	Branch      string         `json:"branch"`
	Path        string         `json:"path"`
	IsDir       bool           `json:"is_dir"`
	Entries     []fileEntryDTO `json:"entries"`
	Crumbs      []crumbDTO     `json:"crumbs"`
	Content     string         `json:"content,omitzero"`
	ContentType string         `json:"content_type,omitzero"`
	Image       bool           `json:"image"`
	Video       bool           `json:"video"`
	Markdown    bool           `json:"markdown"`
	PageSlug    string         `json:"page_slug,omitzero"`
	RawURL      string         `json:"raw_url,omitzero"`
	Size        int            `json:"size"`
	CloneURL    string         `json:"clone_url,omitzero"`
	CanEdit     bool           `json:"can_edit"`
	Empty       bool           `json:"empty"`
}

func toFiles(view usecase.FilesBrowse) filesDTO {
	out := filesDTO{
		Branch:      view.Branch,
		Path:        view.Path,
		IsDir:       view.IsDir,
		Entries:     make([]fileEntryDTO, 0, len(view.Entries)),
		Crumbs:      make([]crumbDTO, 0, len(view.Crumbs)),
		Content:     view.Content,
		ContentType: view.ContentType,
		Image:       view.Image,
		Video:       view.Video,
		Markdown:    view.Markdown,
		Size:        len(view.Raw),
		CanEdit:     view.CanEdit,
		Empty:       view.Empty,
	}

	for _, e := range view.Entries {
		entry := fileEntryDTO{
			Name:     e.Name,
			Path:     e.Path,
			Kind:     e.Kind,
			Size:     e.Size,
			SizeText: e.SizeText,
			Icon:     e.Icon,
			Updated:  e.Updated,
		}
		if e.Kind == domain.EntryFile && domain.IsMarkdownPath(e.Path) {
			entry.PageSlug = domain.SlugFromPath(e.Path)
		}

		out.Entries = append(out.Entries, entry)
	}

	for _, crumb := range view.Crumbs {
		out.Crumbs = append(out.Crumbs, crumbDTO{
			Name: crumb.Name,
			Path: crumb.Path,
		})
	}

	if !view.IsDir && view.Markdown {
		out.PageSlug = domain.SlugFromPath(view.Path)
	}

	return out
}
