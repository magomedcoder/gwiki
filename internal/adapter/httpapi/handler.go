package httpapi

import (
	"context"
	"io/fs"
	"net/http"
	"strings"

	"github.com/magomedcoder/gwiki/internal/adapter/i18n"
	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/gwiki/internal/usecase"
	"github.com/magomedcoder/repo/pkg/httpware"
	"github.com/magomedcoder/repo/pkg/httpx"
)

type Wiki interface {
	OpenBranch(ctx context.Context, name string) (domain.Branch, error)

	VisibleBranches(ctx context.Context, authenticated bool) ([]domain.Branch, error)

	ListBranches(ctx context.Context) ([]domain.Branch, error)

	ViewPage(ctx context.Context, branch, slug string) (usecase.PageView, error)

	ListPages(ctx context.Context, branch string) ([]domain.Page, error)

	EditForm(ctx context.Context, branch, slug string) (usecase.EditForm, error)

	SavePage(ctx context.Context, branch, slug, content, draft string) (string, error)

	StageMedia(ctx context.Context, draft, branch, folder, name string, data []byte, overwrite bool) (usecase.MediaItem, error)

	ListMedia(ctx context.Context, draft, branch string) ([]usecase.MediaItem, error)

	DeleteMedia(ctx context.Context, draft, branch, path string) error

	ReadMedia(ctx context.Context, draft, branch, path string) ([]byte, string, error)

	CreateBranch(ctx context.Context, name string, public bool) (domain.Branch, error)

	SetBranchPublic(ctx context.Context, name string, public bool) error

	DeleteBranch(ctx context.Context, name string) error

	Sitemap(ctx context.Context) ([]usecase.SitemapEntry, error)

	BrowseFiles(ctx context.Context, branch, path string, canEdit bool) (usecase.FilesBrowse, error)

	ListFolders(ctx context.Context, branch string) ([]string, error)

	CreateFile(ctx context.Context, branch, path string, content []byte, asDir bool, actor usecase.Actor) error

	UploadFile(ctx context.Context, branch, folder, name string, data []byte, overwrite bool, actor usecase.Actor) (domain.DirEntry, error)

	DeleteFilePath(ctx context.Context, branch, path string, actor usecase.Actor) error

	MoveFilePath(ctx context.Context, branch, from, to string, actor usecase.Actor) error

	ReadFileBytes(ctx context.Context, branch, path string) ([]byte, string, error)

	Sync(ctx context.Context) error
}

type Auth interface {
	BeginLogin(ctx context.Context, previousToken, client string) (usecase.IssuedSession, error)

	Login(ctx context.Context, challengeToken, csrf, email, password, ip, client string) (usecase.IssuedSession, error)

	Authenticate(ctx context.Context, email, password, ip string) (usecase.Actor, error)

	Resume(ctx context.Context, token, client string) (usecase.Actor, error)

	Logout(ctx context.Context, token string) error

	CreateUser(ctx context.Context, account usecase.Account) error

	ListUsers(ctx context.Context, actorID string) ([]usecase.ManagedUser, error)

	DeleteUser(ctx context.Context, actorID, email string) error

	UpdateUser(ctx context.Context, actorID, currentEmail string, account usecase.Account, blocked bool) error

	ChangeOwnPassword(ctx context.Context, userID, current, next string) error

	SetBlocked(ctx context.Context, actorID, email string, blocked bool) error
}

type WorktreeResetter interface {
	ResetWorktree() error
}

type Options struct {
	Wiki           Wiki
	Auth           Auth
	Bundle         *i18n.Bundle
	Secure         bool
	Home           string
	SiteName       string
	PublicURL      string
	CSRFSecret     string
	Web            http.Handler
	WebFS          fs.FS
	Git            GitBackend
	Resetter       WorktreeResetter
	LoginPerMinute int
}

type Handler struct {
	wiki       Wiki
	auth       Auth
	git        GitBackend
	resetter   WorktreeResetter
	gitLimit   *httpware.RateLimiter
	secure     bool
	home       string
	siteName   string
	publicURL  string
	cookieName string
	csrf       httpware.CSRFConfig
	bundle     *i18n.Bundle
	web        http.Handler
	webFS      fs.FS
	loginLimit *httpware.RateLimiter
}

func New(opts Options) *Handler {
	if opts.Wiki == nil || opts.Auth == nil {
		panic("wiki and auth are required")
	}

	if opts.Bundle == nil {
		panic("i18n bundle is required")
	}

	home := opts.Home
	if home == "" {
		home = domain.DefaultHome
	}

	siteName := strings.TrimSpace(opts.SiteName)
	if siteName == "" {
		siteName = "GWiki"
	}

	perMinute := opts.LoginPerMinute
	if perMinute <= 0 {
		perMinute = 10
	}

	h := &Handler{
		wiki:       opts.Wiki,
		auth:       opts.Auth,
		git:        opts.Git,
		resetter:   opts.Resetter,
		gitLimit:   httpware.NewRateLimiter(120, 60),
		secure:     opts.Secure,
		home:       home,
		siteName:   siteName,
		publicURL:  strings.TrimRight(strings.TrimSpace(opts.PublicURL), "/"),
		cookieName: cookieName(opts.Secure),
		bundle:     opts.Bundle,
		web:        opts.Web,
		webFS:      opts.WebFS,
		loginLimit: httpware.NewRateLimiter(perMinute, max(perMinute/2, 3)),
	}

	h.csrf = httpware.CSRFConfig{
		CookieName:   csrfCookieName(opts.Secure),
		Secure:       opts.Secure,
		Secret:       opts.CSRFSecret,
		SessionToken: h.sessionToken,
	}

	return h
}

func (h *Handler) SetGit(git GitBackend, reset WorktreeResetter) {
	h.git = git
	h.resetter = reset
}

func (h *Handler) Handler() http.Handler {
	root := http.NewServeMux()

	root.Handle("GET /api/auth/csrf", h.lang(http.HandlerFunc(h.csrfToken)))
	root.Handle("/api/", h.lang(h.apiStack()))

	root.Handle("/git", h.lang(h.withActorHTTP(http.HandlerFunc(h.gitHTTP))))
	root.Handle("/git/", h.lang(h.withActorHTTP(http.HandlerFunc(h.gitHTTP))))
	root.Handle("GET /b/{branch}/media/{rest...}", h.lang(h.withActorHTTP(http.HandlerFunc(h.serveMedia))))
	root.Handle("GET /robots.txt", h.lang(http.HandlerFunc(h.robots)))
	root.Handle("GET /sitemap.xml", h.lang(http.HandlerFunc(h.sitemap)))
	root.Handle("/", h.lang(http.HandlerFunc(h.spa)))

	secured := httpware.SecurityHeaders(httpware.SecurityConfig{
		Secure:  h.secure,
		CSP:     contentSecurityPolicy,
		Trusted: httpware.DefaultTrust.Contains,
	})(root)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/git" || strings.HasPrefix(r.URL.Path, "/git/") {
			root.ServeHTTP(w, r)
			return
		}

		secured.ServeHTTP(w, r)
	})
}

const contentSecurityPolicy = "" +
	"default-src 'self'; " +
	"script-src 'self'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; " +
	"media-src 'self'; " +
	"font-src 'self'; " +
	"connect-src 'self'; " +
	"worker-src 'self'; " +
	"manifest-src 'self'; " +
	"object-src 'none'; " +
	"base-uri 'none'; " +
	"frame-ancestors 'none'; " +
	"form-action 'self'"

func (h *Handler) apiStack() http.Handler {
	router := httpx.New()
	h.registerAPI(router)

	var next http.Handler = router.Handler()
	next = httpware.CSRF(h.csrf)(next)
	next = httpware.MaxBody(maxAPIBody)(next)
	next = httpware.Logger(next)

	return next
}

const maxAPIBody = domain.MaxMediaBytes + 1<<20

func (h *Handler) registerAPI(r *httpx.Router) {
	anon := r.Group("/api", h.withActor)
	user := r.Group("/api", h.requireAuth)
	admin := r.Group("/api", h.requireAdmin)
	limited := r.Group("/api", httpx.HTTPMiddleware(httpware.RateLimitIP(h.loginLimit)), h.withActor)

	anon.GET("/health", h.health)
	anon.GET("/site", h.site)
	anon.GET("/auth/me", h.me)
	limited.POST("/auth/login", h.login)
	user.POST("/auth/logout", h.logout)
	user.POST("/account/password", h.changePassword)

	anon.GET("/branches", h.listBranches)
	admin.POST("/branches", h.createBranch)
	admin.PATCH("/branches/{name}", h.updateBranch)
	admin.DELETE("/branches/{name}", h.deleteBranch)

	anon.GET("/branches/{branch}/pages", h.listPages)
	anon.GET("/branches/{branch}/pages/{slug...}", h.getPage)
	user.PUT("/branches/{branch}/pages/{slug...}", h.savePage)
	anon.GET("/branches/{branch}/history", h.history)
	user.GET("/branches/{branch}/edit", h.editForm)

	anon.GET("/branches/{branch}/folders", h.listFolders)
	user.GET("/branches/{branch}/files", h.browseFiles)
	user.GET("/branches/{branch}/files/raw", h.rawFile)
	user.POST("/branches/{branch}/files", h.mutateFiles)
	user.POST("/branches/{branch}/files/move", h.moveFile)
	user.DELETE("/branches/{branch}/files", h.deleteFile)

	user.GET("/media", h.listMedia)
	user.POST("/media", h.uploadMedia)
	user.DELETE("/media", h.deleteMedia)

	user.POST("/preview", h.preview)

	admin.GET("/users", h.listUsers)
	admin.POST("/users", h.createUser)
	admin.PATCH("/users/{email}", h.updateUser)
	admin.DELETE("/users/{email}", h.deleteUser)

	missing := r.Group("/api")
	missing.GET("/{rest...}", h.apiNotFound)
	missing.POST("/{rest...}", h.apiNotFound)
	missing.PUT("/{rest...}", h.apiNotFound)
	missing.PATCH("/{rest...}", h.apiNotFound)
	missing.DELETE("/{rest...}", h.apiNotFound)
}

func (h *Handler) health(c *httpx.Context) error {
	return httpx.OK(c, map[string]string{"status": "ok"})
}

func (h *Handler) apiNotFound(c *httpx.Context) error {
	return h.errorCode(c, http.StatusNotFound, "not_found")
}
