// Package i18n looks up the user-facing texts of a program: one catalog of
// key → text per language, English ("en") the base the others fall back to.
//
//	var t = i18n.New(i18n.Catalogs{"en": en, "hu": hu}, i18n.Detect(os.Getenv("LANG")))
//	t.T("files.count", n) // fmt.Sprintf of the text of files.count
//
// A program's own test calls [Missing] so that no language lacks a key.
package i18n

import (
	"fmt"
	"sort"
	"strings"
)

// Base is the language every other falls back to.
const Base = "en"

// Catalogs are the texts by language, then by key.
type Catalogs map[string]map[string]string

// Translator looks up texts in one language and falls back to [Base]. The
// zero value finds no text and gives back the keys.
type Translator struct {
	catalogs Catalogs
	lang     string
}

// New returns the translator of lang over catalogs; a language catalogs
// does not have gives [Base].
func New(catalogs Catalogs, lang string) Translator {
	if _, ok := catalogs[lang]; !ok {
		lang = Base
	}
	return Translator{catalogs: catalogs, lang: lang}
}

// Detect picks the language from a locale value such as hu_HU.UTF-8: "hu"
// for a Hungarian one, [Base] otherwise.
func Detect(locale string) string {
	if strings.HasPrefix(strings.ToLower(locale), "hu") {
		return "hu"
	}
	return Base
}

// Lang is the language in use.
func (t Translator) Lang() string { return t.lang }

// Lookup returns the text of key in the language in use, else in [Base];
// ok is false when neither has it.
func (t Translator) Lookup(key string) (text string, ok bool) {
	if text, ok = t.catalogs[t.lang][key]; ok {
		return text, true
	}
	text, ok = t.catalogs[Base][key]
	return text, ok
}

// T returns the text of key formatted with args (fmt.Sprintf when there
// are args); a key no catalog has comes back as it is.
func (t Translator) T(key string, args ...any) string {
	text, ok := t.Lookup(key)
	if !ok {
		return key
	}
	if len(args) == 0 {
		return text
	}
	return fmt.Sprintf(text, args...)
}

// Missing lists, sorted, every "lang: key" where a language lacks a key
// that another one has. Empty means the catalogs match.
func Missing(catalogs Catalogs) []string {
	all := map[string]bool{}
	for _, c := range catalogs {
		for k := range c {
			all[k] = true
		}
	}
	var out []string
	for lang, c := range catalogs {
		for k := range all {
			if _, ok := c[k]; !ok {
				out = append(out, lang+": "+k)
			}
		}
	}
	sort.Strings(out)
	return out
}
