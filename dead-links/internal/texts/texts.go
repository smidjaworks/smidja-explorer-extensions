// Package texts holds the extension's words, read from locales/<lang>.json:
// a text by key in the request's language, English the fallback, with
// {name} placeholders filled in.
package texts

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// Fallback is the language every key must have.
const Fallback = "en"

// Texts are the words by language and key.
type Texts struct {
	byLang map[string]map[string]string
}

// Load reads every locales/*.json of fsys.
func Load(fsys fs.FS) (*Texts, error) {
	names, err := fs.Glob(fsys, "locales/*.json")
	if err != nil {
		return nil, err
	}
	t := &Texts{byLang: map[string]map[string]string{}}
	for _, name := range names {
		words, err := readWords(fsys, name)
		if err != nil {
			return nil, err
		}
		t.byLang[strings.TrimSuffix(path.Base(name), ".json")] = words
	}
	if _, ok := t.byLang[Fallback]; !ok {
		return nil, fmt.Errorf("locales/%s.json is missing", Fallback)
	}
	return t, nil
}

func readWords(fsys fs.FS, name string) (map[string]string, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	words := map[string]string{}
	if err := json.Unmarshal(raw, &words); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return words, nil
}

// Languages lists the languages there are words for, sorted.
func (t *Texts) Languages() []string {
	langs := make([]string, 0, len(t.byLang))
	for l := range t.byLang {
		langs = append(langs, l)
	}
	sort.Strings(langs)
	return langs
}

// Has reports whether the fallback language has key.
func (t *Texts) Has(key string) bool {
	_, ok := t.byLang[Fallback][key]
	return ok
}

// Get is the text of key in lang (else English) with args, given as name
// and value pairs, put in place of {name}.
func (t *Texts) Get(lang, key string, args ...any) string {
	s, ok := t.byLang[lang][key]
	if !ok {
		s, ok = t.byLang[Fallback][key]
	}
	if !ok {
		return key
	}
	return fill(s, args)
}

func fill(s string, args []any) string {
	pairs := make([]string, 0, len(args))
	for i := 0; i+1 < len(args); i += 2 {
		pairs = append(pairs, "{"+fmt.Sprint(args[i])+"}", fmt.Sprint(args[i+1]))
	}
	return strings.NewReplacer(pairs...).Replace(s)
}

// All is key's text in every language that has it.
func (t *Texts) All(key string) map[string]string {
	out := map[string]string{}
	for lang, words := range t.byLang {
		if s, ok := words[key]; ok {
			out[lang] = s
		}
	}
	return out
}
