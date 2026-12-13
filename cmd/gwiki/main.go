package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/magomedcoder/gwiki"
	"github.com/magomedcoder/gwiki/internal/adapter/git"
	"github.com/magomedcoder/gwiki/internal/adapter/httpapi"
	"github.com/magomedcoder/gwiki/internal/adapter/i18n"
	"github.com/magomedcoder/gwiki/internal/adapter/password"
	"github.com/magomedcoder/gwiki/internal/adapter/sqlite"
	"github.com/magomedcoder/gwiki/internal/domain"
	"github.com/magomedcoder/gwiki/internal/usecase"
	"github.com/magomedcoder/gwiki/langs"
	"github.com/magomedcoder/repo/pkg/httpware"
	"github.com/magomedcoder/repo/pkg/netutil"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "user" {
		if err := runUser(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}

	data := flag.String("data", "./data", "")
	addr := flag.String("addr", ":8000", "")
	secure := flag.Bool("secure", false, "")
	pepper := flag.String("pepper", "", "")
	csrfSecret := flag.String("csrf-secret", "", "")
	trusted := flag.String("trusted-proxies", "", "")
	siteName := flag.String("site-name", "GWiki", "")
	publicURL := flag.String("public-url", "", "")
	homeFlag := flag.String("home", "README.md", "")
	langFlag := flag.String("lang", i18n.DefaultLang, "")
	flag.Parse()

	home, err := domain.HomeSlug(*homeFlag)
	if err != nil {
		log.Fatalf("главная страница: %v", err)
	}

	defaultLang := i18n.Normalize(*langFlag)
	if defaultLang == "" {
		log.Fatalf("язык: некорректный код %q", *langFlag)
	}

	nets, err := netutil.ParseCIDRs(splitList(*trusted))
	if err != nil {
		log.Fatalf("доверенные прокси: %v", err)
	}
	httpware.SetTrustedProxies(nets)

	paths := pathsFrom(*data)
	content, err := git.NewLocal(paths.Repo)
	if err != nil {
		log.Fatalf("репозиторий: %v", err)
	}

	db, err := sqlite.Open(paths.DB)
	if err != nil {
		log.Fatalf("база: %v", err)
	}
	defer func() { _ = db.Close() }()

	hasher, err := loadHasher(*pepper)
	if err != nil {
		log.Fatalf("пароль: %v", err)
	}

	wiki := usecase.New(db, db, content)
	wiki.SetStagingRoot(paths.Staging)
	if err := wiki.EnsureDefault(context.Background()); err != nil {
		log.Fatalf("ветки: %v", err)
	}
	
	if err := wiki.EnsureHome(context.Background(), home, defaultLang); err != nil {
		log.Fatalf("главная страница: %v", err)
	}

	if err := wiki.Sync(context.Background()); err != nil {
		log.Fatalf("синхронизация: %v", err)
	}

	auth := usecase.NewAuth(db, db, db, hasher)
	if err := auth.EnsureAdmin(context.Background()); err != nil {
		log.Fatalf("пользователи: %v", err)
	}

	if n, err := auth.UserCount(context.Background()); err != nil {
		log.Fatalf("пользователи: %v", err)
	} else if n == 0 {
		log.Printf("нет пользователей: gwiki user add -data %s -email gwiki@example.com -name Имя -surname Фамилия", paths.Root)
	}

	bundle, err := i18n.LoadWithDefault(langs.FS, defaultLang)
	if err != nil {
		log.Fatalf("локали: %v", err)
	}

	if !bundle.Supported(defaultLang) {
		log.Fatalf("язык: нет локали %q", defaultLang)
	}

	webFS, err := gwiki.WebFS()
	if err != nil {
		log.Fatalf("интерфейс: %v", err)
	}

	web, err := gwiki.WebHandler()
	if err != nil {
		log.Fatalf("интерфейс: %v", err)
	}

	handler := httpapi.New(httpapi.Options{
		Wiki:       wiki,
		Auth:       auth,
		Bundle:     bundle,
		Secure:     *secure,
		Home:       home,
		SiteName:   *siteName,
		PublicURL:  *publicURL,
		CSRFSecret: resolveCSRFSecret(*csrfSecret, *pepper),
		Web:        web,
		WebFS:      webFS,
		Git:        &git.HTTPBackend{Store: content},
		Resetter:   content,
	})

	if !*secure {
		log.Printf("куки сессии без постоянной защиты: для защищённого соединения укажите -secure")
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("GWiki запущен на %s (каталог %s, язык %s)", *addr, paths.Root, bundle.Default())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("сервер: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Printf("остановка")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("остановка: %v", err)
	}
}

func splitList(raw string) []string {
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}

	return out
}

func resolveCSRFSecret(explicit, pepper string) string {
	if explicit != "" {
		return explicit
	}

	if pepper != "" {
		mac := hmac.New(sha256.New, []byte(pepper))
		_, _ = mac.Write([]byte("gwiki-csrf-v1"))
		return hex.EncodeToString(mac.Sum(nil))
	}

	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		log.Fatalf("csrf: %v", err)
	}

	log.Printf("предупреждение: задайте -csrf-secret или -pepper; сейчас CSRF-ключ временный и сбросится при перезапуске (для production это недопустимо)")
	return hex.EncodeToString(buf)
}

func loadHasher(raw string) (*password.Hasher, error) {
	if len(raw) < 16 {
		log.Printf("предупреждение: задайте -pepper длиной от 16 символов, один и тот же для команд user и сервера")
	}

	var pepper []byte
	if raw != "" {
		pepper = []byte(raw)
	}

	return password.Recommended(pepper)
}
