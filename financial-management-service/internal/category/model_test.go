package category

import (
	"testing"

	"financial-management-service/internal/platform/i18n"
)

func TestDefaultCategoryFollowsLanguage(t *testing.T) {
	c := &Category{Name: "Food & Drinks", Key: "food_drinks"}
	if got := c.displayName(i18n.VI); got != "Ăn uống" {
		t.Errorf("vi = %q", got)
	}
	if got := c.displayName(i18n.EN); got != "Food & Drinks" {
		t.Errorf("en = %q", got)
	}
}

func TestCustomCategoryKeepsItsName(t *testing.T) {
	c := &Category{Name: "Cà phê"}
	if got := c.displayName(i18n.EN); got != "Cà phê" {
		t.Errorf("custom name = %q", got)
	}
}

func TestEveryDefaultCategoryIsTranslated(t *testing.T) {
	for _, d := range defaultCategories {
		for _, lang := range []i18n.Lang{i18n.EN, i18n.VI} {
			if name := defaultName(d.Key, lang); name == "category.default."+d.Key {
				t.Errorf("%s has no %s name in locales/%s.yaml", d.Key, lang, lang)
			}
		}
	}
}

func TestCustomCategoryNamesPerLanguage(t *testing.T) {
	c := &Category{Name: "Pets", Names: map[string]string{"en": "Pets", "vi": "Thú cưng"}}
	if got := c.displayName(i18n.VI); got != "Thú cưng" {
		t.Errorf("vi = %q", got)
	}
	only := &Category{Name: "Cà phê", Names: map[string]string{"vi": "Cà phê"}}
	if got := only.displayName(i18n.EN); got != "Cà phê" {
		t.Errorf("missing en falls back, got %q", got)
	}
}

func TestRenamingADefaultCategory(t *testing.T) {
	c := &Category{Name: "Food & Drinks", Key: "food_drinks"}
	if !c.matchesDefault(c.names()) {
		t.Fatal("the default names must match")
	}
	c.rename(map[string]string{"vi": "Ăn ngoài"})
	if c.Key != "" || c.Name != "Ăn ngoài" || c.displayName(i18n.EN) != "Ăn ngoài" {
		t.Errorf("after rename = %+v", c)
	}
}

func TestCleanNames(t *testing.T) {
	names, err := cleanNames(map[string]string{"en": " Pets ", "vi": ""})
	if err != nil || len(names) != 1 || names["en"] != "Pets" {
		t.Errorf("names = %v, err = %v", names, err)
	}
	if _, err := cleanNames(map[string]string{"vi": " "}); err == nil {
		t.Error("blank names must fail")
	}
	if _, err := cleanNames(map[string]string{"fr": "Animaux"}); err == nil {
		t.Error("unsupported language must fail")
	}
}
