package i18n

import (
	"regexp"
	"slices"
	"testing"
)

func loadCatalog(t *testing.T) *Catalog {
	t.Helper()
	c, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestLanguagesHaveTheSameMessages(t *testing.T) {
	c := loadCatalog(t)
	placeholder := regexp.MustCompile(`%[a-z]`)
	for _, l := range Languages {
		for key, message := range c.messages[l] {
			if message == "" {
				t.Errorf("%s: %q is empty", l, key)
			}
			for _, other := range Languages {
				translation, ok := c.messages[other][key]
				if !ok {
					t.Errorf("%q exists in %s but not in %s", key, l, other)
					continue
				}
				if !slices.Equal(placeholder.FindAllString(message, -1), placeholder.FindAllString(translation, -1)) {
					t.Errorf("%q has different placeholders in %s and %s", key, l, other)
				}
			}
		}
	}
}

func TestTranslate(t *testing.T) {
	c := loadCatalog(t)
	if got := c.Translate(English, "home.greeting", "Nico"); got != "Hello, Nico" {
		t.Errorf("greeting = %q", got)
	}
	if got := c.Translate(Italian, "no.such.key"); got != "no.such.key" {
		t.Errorf("unknown key = %q, want the key itself", got)
	}
}

func TestFromBrowser(t *testing.T) {
	tests := map[string]Language{
		"":                        Italian,
		"it-IT,it;q=0.9,en;q=0.8": Italian,
		"en-US,en;q=0.9":          English,
		"de-DE,en;q=0.5":          English,
		"ja":                      Italian,
	}
	for header, want := range tests {
		if got := FromBrowser(header); got != want {
			t.Errorf("FromBrowser(%q) = %q, want %q", header, got, want)
		}
	}
}

func TestParseLanguage(t *testing.T) {
	if l, ok := ParseLanguage("en"); !ok || l != English {
		t.Errorf("ParseLanguage(en) = %q, %v", l, ok)
	}
	if _, ok := ParseLanguage("fr"); ok {
		t.Error("ParseLanguage(fr) is accepted")
	}
}
