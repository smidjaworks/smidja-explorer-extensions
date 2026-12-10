# Agent guide

smidja explorer's extensions, one folder each. The protocol, the explorer profile and the schema are in the `smidja-extensions` repository beside this one: read `docs/core/protocol.md`, `docs/core/hooks.md`, `docs/core/manifest.md` and `docs/profiles/explorer.md` before changing an extension, and do not edit that repository from here.

## Rules

- **One folder per extension**, named by its `id`. Each holds:
  - `extension.json`, valid against `schema/explorer-1.json`; its texts as `%key%`;
  - `locales/en.json` (required) and `locales/cs.json`, the same keys in both, Czech written properly; the tool's own sentences come from them too, in the request's `language`;
  - its runtime: a `Dockerfile` (and `.dockerignore`) for `docker`, or what its `run` names;
  - tests that validate the served manifest, every reply and every progress line against the family schema, skipping with a message when the schema file is absent.
- A tool checks `X-Smidja-Key` on every request (`checksKey: true`) and never logs the key.
- Errors in the protocol's shape: HTTP 200 with `{"protocol": 1, "error": {"code", "message"}}`; `unsupported` for a hook point not served, `invalid` for a request not understood.
- A tool in Docker cannot call `rl`: it works on what the app sends.
- An extension in Go is its own module (`smidja.app/extensions/<id>`), standard library in the program; `gofmt -l .` empty, `go vet ./...`, `go test ./...` and `golangci-lint run ./...` with no issues. Functions short: at most 60 lines, 40 statements, complexity 15.
- Text files use LF line endings (`.gitattributes`).
- The code is MIT. A dependency needs a licence MIT code can ship, and a line in README's Licences.
- A new extension gets a row in README's table and a section on how to build, run and add it.

## Known limits of this machine

- The 64-bit Go is `C:\Program Files\Go\bin`; put it first on `PATH` and set `GOARCH=amd64`.
- The Docker engine is not always running; an image build is then untested.
