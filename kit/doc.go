// Package kit is the code the extensions of this repository share: only
// what more than one of them uses, all of it standard library but the
// tests' schema check.
//
//   - protocol: the family protocol's envelope, errors and progress lines,
//     the explorer profile's requests and replies, and the core blocks;
//     writing them to HTTP.
//   - texts: an extension's words from locales/*.json, and its manifest as
//     GET /extension serves it.
//   - serve: the HTTP side every extension has: the key on every request,
//     GET /extension, POST /hooks/{hook} sent to the extension's hooks,
//     errors in the protocol's shape; and the program's start and stop.
//   - exttest: for tests: JSON checked against the family schema, calls
//     made as the app makes them, and the extension's own files checked
//     (manifest, locales, icon).
package kit
