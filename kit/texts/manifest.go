package texts

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Served is the manifest as GET /extension answers it: every %key% text
// resolved to its words in every language there is, and without run.
func (t *Texts) Served(manifest []byte) ([]byte, error) {
	var m map[string]any
	if err := json.Unmarshal(manifest, &m); err != nil {
		return nil, fmt.Errorf("extension.json: %w", err)
	}
	delete(m, "run")
	if err := t.resolveTexts(m); err != nil {
		return nil, err
	}
	return json.Marshal(m)
}

func (t *Texts) resolveTexts(m map[string]any) error {
	for _, field := range []string{"name", "about"} {
		if err := t.resolveField(m, field); err != nil {
			return err
		}
	}
	for _, list := range []struct{ key, field string }{{"commands", "label"}, {"places", "title"}} {
		items, _ := m[list.key].([]any)
		for _, item := range items {
			obj, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if err := t.resolveField(obj, list.field); err != nil {
				return err
			}
		}
	}
	return nil
}

func (t *Texts) resolveField(obj map[string]any, field string) error {
	s, ok := obj[field].(string)
	if !ok || !strings.HasPrefix(s, "%") || !strings.HasSuffix(s, "%") || len(s) < 3 {
		return nil
	}
	key := s[1 : len(s)-1]
	if !t.Has(key) {
		return fmt.Errorf("%s: key %q is not in locales/%s.json", field, key, Fallback)
	}
	obj[field] = t.All(key)
	return nil
}
