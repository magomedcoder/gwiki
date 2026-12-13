package i18n

import (
	"testing"
	"testing/fstest"

	"github.com/magomedcoder/gwiki/langs"
)

func TestLoadAndFallback(t *testing.T) {
	bundle, err := Load(langs.FS)
	if err != nil {
		t.Fatal(err)
	}

	if !bundle.Supported("ru") || !bundle.Supported("en") {
		t.Fatalf("supported %+v", bundle.Languages())
	}

	if got := bundle.T("en", "unauthorized"); got != "Sign in required." {
		t.Fatalf("en = %q", got)
	}

	if got := bundle.T("ru", "unauthorized"); got != "Требуется вход." {
		t.Fatalf("ru = %q", got)
	}

	if got := bundle.T("de", "unauthorized"); got != "Требуется вход." {
		t.Fatalf("fallback = %q", got)
	}

	if got := bundle.T("en", "missing.key"); got != "missing.key" {
		t.Fatalf("missing = %q", got)
	}

	if got := bundle.Locale("en"); got != "en_US" {
		t.Fatalf("locale = %q", got)
	}

	langs := bundle.Languages()
	if len(langs) != 2 || langs[0].Code != "en" || langs[0].Label != "English" {
		t.Fatalf("languages %+v", langs)
	}
}

func TestEmbeddedCatalogsHaveSameKeys(t *testing.T) {
	bundle, err := Load(langs.FS)
	if err != nil {
		t.Fatal(err)
	}

	for key := range bundle.messages["en"] {
		if _, ok := bundle.messages["ru"][key]; !ok {
			t.Errorf("ru is missing %q", key)
		}
	}

	for key := range bundle.messages["ru"] {
		if _, ok := bundle.messages["en"][key]; !ok {
			t.Errorf("en is missing %q", key)
		}
	}
}

func TestResolveOrder(t *testing.T) {
	bundle, err := Load(langs.FS)
	if err != nil {
		t.Fatal(err)
	}

	if got := bundle.Resolve("en", "ru"); got != "en" {
		t.Fatalf("cookie = %q", got)
	}

	if got := bundle.Resolve("de", "en-US,en;q=0.8"); got != "en" {
		t.Fatalf("accept = %q", got)
	}

	if got := bundle.Resolve("", "fr"); got != "ru" {
		t.Fatalf("default = %q", got)
	}
}

func TestParseAcceptLanguage(t *testing.T) {
	got := ParseAcceptLanguage("fr-CH, fr;q=0.9, en;q=0.8, de;q=0.7, *;q=0.5", []string{"ru", "en"})
	if got != "en" {
		t.Fatalf("got %q", got)
	}
}

func TestNormalize(t *testing.T) {
	if got := Normalize("en-US"); got != "en" {
		t.Fatalf("got %q", got)
	}

	if got := Normalize(" RU_ru "); got != "ru" {
		t.Fatalf("got %q", got)
	}
}

func TestMissingLocales(t *testing.T) {
	_, err := Load(fstest.MapFS{})
	if err == nil {
		t.Fatal("expected error")
	}
}
