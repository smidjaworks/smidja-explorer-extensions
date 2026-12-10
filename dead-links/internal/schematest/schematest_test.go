package schematest

import "testing"

// The validator must refuse what the schema refuses, or every check passes
// for nothing.
func TestRefusesWhatTheSchemaRefuses(t *testing.T) {
	s := Load(t)
	bad := map[string]string{
		"manifest":          `{"protocol":[1],"app":"explorer","profile":[1],"id":"x","version":"1","name":"%name%","about":"%about%","hooks":[],"icon":{"file":"../icon.svg"}}`,
		"reply":             `{"protocol":1}`,
		"filesCommandReply": `{"tags":{}}`,
		"progressLine":      `{"progress":{"total":3}}`,
	}
	for def, doc := range bad {
		if s.Validate(def, []byte(doc)) == nil {
			t.Errorf("%s passed: %s", def, doc)
		}
	}
}
