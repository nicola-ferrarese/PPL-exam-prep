// Package i18n translates the interface. Questions are always in Italian and
// are not translated.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"

	"golang.org/x/text/language"
)

// Language is a language of the interface.
type Language string

const (
	Italian Language = "it"
	English Language = "en"
)

// Languages lists the supported languages. The first one is the default.
var Languages = []Language{Italian, English}

//go:embed it.json en.json
var messageFiles embed.FS

// ParseLanguage reports whether s names a supported language.
func ParseLanguage(s string) (Language, bool) {
	for _, l := range Languages {
		if string(l) == s {
			return l, true
		}
	}
	return "", false
}

// browserMatcher picks the best language for a browser. Its order must match
// Languages.
var browserMatcher = language.NewMatcher([]language.Tag{language.Italian, language.English})

// FromBrowser picks a language from an Accept-Language header.
func FromBrowser(acceptLanguage string) Language {
	_, index := language.MatchStrings(browserMatcher, acceptLanguage)
	return Languages[index]
}

// Catalog holds the messages of every language.
type Catalog struct {
	messages map[Language]map[string]string
}

// LoadCatalog reads the messages embedded in the binary.
func LoadCatalog() (*Catalog, error) {
	catalog := &Catalog{messages: make(map[Language]map[string]string)}
	for _, l := range Languages {
		file := string(l) + ".json"
		data, err := messageFiles.ReadFile(file)
		if err != nil {
			return nil, err
		}
		var messages map[string]string
		if err := json.Unmarshal(data, &messages); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		catalog.messages[l] = messages
	}
	return catalog, nil
}

// Translate returns the message for key, with args filled in as in
// fmt.Sprintf. An unknown key is returned as it is, so the mistake is visible
// but the page still works.
func (c *Catalog) Translate(l Language, key string, args ...any) string {
	message, ok := c.messages[l][key]
	if !ok {
		return key
	}
	if len(args) == 0 {
		return message
	}
	return fmt.Sprintf(message, args...)
}

// Has reports whether key exists in every language.
func (c *Catalog) Has(key string) bool {
	for _, messages := range c.messages {
		if _, ok := messages[key]; !ok {
			return false
		}
	}
	return true
}
