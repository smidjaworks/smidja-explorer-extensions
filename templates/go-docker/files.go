// Package extension holds the extension's own files, embedded in the
// program: the manifest (extension.json) and its words (locales/). The
// program is in cmd/; its hooks are in internal/hook.
package extension

import "embed"

// Files are extension.json and locales/*.json, as the package ships them.
//
//go:embed extension.json locales/*.json
var Files embed.FS
