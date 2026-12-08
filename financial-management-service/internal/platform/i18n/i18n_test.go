package i18n

import (
	"context"
	"testing"
)

func TestLocalesAreLoaded(t *testing.T) {
	for _, lang := range []Lang{EN, VI} {
		if !Supported(string(lang)) {
			t.Fatalf("locales/%s.yaml was not loaded", lang)
		}
	}
	if got := T(VI, "category.default.food_drinks", nil); got != "Ăn uống" {
		t.Errorf("nested key = %q", got)
	}
}

func TestContextLanguage(t *testing.T) {
	if got := FromContext(context.Background()); got != Default {
		t.Errorf("default = %s", got)
	}
	if got := FromContext(WithLang(context.Background(), VI)); got != VI {
		t.Errorf("from context = %s", got)
	}
}

func TestCatalogsHaveTheSameKeys(t *testing.T) {
	english := catalogs[Default]
	for lang, catalog := range catalogs {
		for key := range english {
			if _, ok := catalog[key]; !ok {
				t.Errorf("%s: missing key %q", lang, key)
			}
		}
		for key := range catalog {
			if _, ok := english[key]; !ok {
				t.Errorf("%s: key %q is not in the English catalog", lang, key)
			}
		}
	}
}

func TestParse(t *testing.T) {
	cases := map[string]Lang{
		"":                        EN,
		"vi":                      VI,
		"vi-VN,vi;q=0.9,en;q=0.8": VI,
		"en-US,en;q=0.9":          EN,
		"fr-FR,vi;q=0.8":          VI,
		"fr":                      EN,
	}
	for header, want := range cases {
		if got := Parse(header); got != want {
			t.Errorf("Parse(%q) = %s, want %s", header, got, want)
		}
	}
}

func TestT(t *testing.T) {
	if got := T(VI, "category.in_use", Params{"count": 3}); got != "Danh mục này đang được dùng bởi 3 giao dịch. Hãy đổi hoặc xóa các giao dịch đó trước." {
		t.Errorf("unexpected text: %s", got)
	}
	if got := T(Lang("de"), "budget.not_found", nil); got != "Budget not found." {
		t.Errorf("fallback to English failed: %s", got)
	}
	if got := T(EN, "no.such.key", nil); got != "no.such.key" {
		t.Errorf("unknown key should return the key, got %s", got)
	}
}
