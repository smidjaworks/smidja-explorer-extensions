// Package extension holds the extension's own files, embedded in the
// program: the manifest (extension.json) and its words (locales/). The
// program is in cmd/; its hooks are in internal/hook. The canvas
// component (ui/timer/) is not embedded: the app serves it from the
// extension's folder into its closed frame.
package extension

import "embed"

// Files are extension.json and locales/*.json, as the package ships them.
//
//go:embed extension.json locales/*.json
var Files embed.FS
