// Package deadlinks holds the extension's own files, embedded in the
// program: the manifest (extension.json) and its words (locales/). The
// program is in cmd/dead-links; the server, the link checker and the
// protocol's types are in internal/.
package deadlinks

import "embed"

// Files are extension.json and locales/*.json, as the package ships them.
//
//go:embed extension.json locales/*.json
var Files embed.FS
