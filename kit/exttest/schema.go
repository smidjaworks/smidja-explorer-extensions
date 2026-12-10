// Package schematest validates JSON against the smidja family's explorer
// schema, for tests: smidja-extensions/schema/explorer-1.json beside this
// repository (or the file SMIDJA_SCHEMA names). A test is skipped with a
// message when the file is not there.
package schematest

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/dlclark/regexp2"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// id is the schema's $id.
const id = "https://smidja.app/schema/extensions/explorer-1.json"

// Schema compiles the schema's definitions by name.
type Schema struct {
	mu       sync.Mutex
	compiler *jsonschema.Compiler
	defs     map[string]*jsonschema.Schema
}

// Load finds and reads the schema, or skips the test.
func Load(t testing.TB) *Schema {
	t.Helper()
	path := Path()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("the family schema is not at %s (clone smidja-extensions beside this repository, or set SMIDJA_SCHEMA): %v", path, err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	c := jsonschema.NewCompiler()
	c.UseRegexpEngine(ecmaRegexp) // the schema's patterns use look-ahead
	if err := c.AddResource(id, doc); err != nil {
		t.Fatalf("schema: %v", err)
	}
	return &Schema{compiler: c, defs: map[string]*jsonschema.Schema{}}
}

// Path is where the schema is looked for.
func Path() string {
	if p := os.Getenv("SMIDJA_SCHEMA"); p != "" {
		return p
	}
	return filepath.Join(moduleRoot(), "..", "..", "smidja-extensions", "schema", "explorer-1.json")
}

func moduleRoot() string {
	dir, _ := os.Getwd()
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d
		}
		if filepath.Dir(d) == d {
			return dir
		}
	}
}

// Check fails the test unless doc (raw JSON or any value) is valid against
// the definition def, e.g. "manifest", "reply", "filesCommandReply".
func (s *Schema) Check(t testing.TB, def string, doc any) {
	t.Helper()
	if err := s.Validate(def, doc); err != nil {
		t.Errorf("not a valid %s: %v\n%v", def, err, doc)
	}
}

// Validate answers why doc is not a valid def, or nil.
func (s *Schema) Validate(def string, doc any) error {
	v, err := toValue(doc)
	if err != nil {
		return err
	}
	sch, err := s.def(def)
	if err != nil {
		return err
	}
	return sch.Validate(v)
}

func (s *Schema) def(name string) (*jsonschema.Schema, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sch, ok := s.defs[name]; ok {
		return sch, nil
	}
	sch, err := s.compiler.Compile(id + "#/$defs/" + name)
	if err != nil {
		return nil, err
	}
	s.defs[name] = sch
	return sch, nil
}

func toValue(doc any) (any, error) {
	raw, ok := doc.([]byte)
	if !ok {
		var err error
		if raw, err = json.Marshal(doc); err != nil {
			return nil, err
		}
	}
	return jsonschema.UnmarshalJSON(bytes.NewReader(raw))
}

type ecma regexp2.Regexp

func (re *ecma) MatchString(s string) bool {
	ok, err := (*regexp2.Regexp)(re).MatchString(s)
	return err == nil && ok
}

func (re *ecma) String() string { return (*regexp2.Regexp)(re).String() }

func ecmaRegexp(s string) (jsonschema.Regexp, error) {
	re, err := regexp2.Compile(s, regexp2.ECMAScript)
	if err != nil {
		return nil, err
	}
	return (*ecma)(re), nil
}
