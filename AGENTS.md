# Agent guide

smidja explorer's extensions, every one of them, one folder each under `extensions/`. The protocol, the explorer profile and the schema are in the `smidja-extensions` repository beside this one: read `docs/core/protocol.md`, `docs/core/hooks.md`, `docs/core/manifest.md`, `docs/core/trust.md`, `docs/profiles/explorer.md` and `docs/distribution.md` before changing an extension, and do not edit that repository from here. The layout and the commands are in [README.md](README.md).

## Rules

### An extension

- **One folder per extension**, `extensions/<id>/`, named by its `id`, self-contained. Each holds:
  - `extension.json`, valid against `schema/explorer-1.json`; its texts as `%key%`;
  - `locales/en.json` (required) and `locales/cs.json`, the same keys in both, Czech written properly; the tool's own sentences come from them too, in the request's `language`;
  - its runtime: a `Dockerfile` (with `Dockerfile.dockerignore`, the build context being the root) for `docker`, or what its `run` names. Go is not a runtime: a Go tool ships as an `exe` or an image (manifest §4);
  - its own tests, which validate the served manifest, every reply and every progress line against the family schema (`kit/exttest`), skipping with a message when the schema file is absent;
  - its `README.md`: what it does, its variables, how to build, run and add it.
- **The checks pass**: its tests, `task lint`, and smidja explorer's conformance check (`task check -- -live <id>`, or `-address` for a tool run by hand; hooks §9).
- **Loopback only**: a tool serves plain HTTP for the app on loopback; in Docker it listens inside the container and the app publishes it only on the host's `127.0.0.1`. The image needs no mounts, no host network, no privileges (manifest §4).
- A tool checks `X-Smidja-Key` on every request (`checksKey: true`) and never logs the key.
- Errors in the protocol's shape: HTTP 200 with `{"protocol": 1, "error": {"code", "message"}}`, the message in the request's language, at most 500 characters; `unsupported` for a hook point not served, `invalid` for a request not understood.
- **Never the owner's files**: a tool never deletes, moves, renames or writes over a file of the owner's, and changes nothing of the app's; it acts only through what its replies ask (tags, a toast, a view), within the permissions granted (trust §5).
- It asks only for the permissions it uses; the served manifest asks for nothing more than the file. A tool that contacts services names them in `declaresHosts` (and says `declaresSourceHosts` when it contacts the sites in the files' sources).
- It installs and fetches nothing to run: a package is complete; something missing is answered `unavailable` with `needs` on the handshake (manifest §4, distribution §9).
- A tool in Docker cannot call `rl`: it works on what the app sends.

### Code

- An extension in Go is its own module (`smidja.app/extensions/<id>`) in `go.work`, reaching `kit` by `replace smidja.app/extensions/kit => ../../kit`; standard library in the program. `gofmt -l .` empty, `go vet ./...`, `go test ./...` and `golangci-lint run ./...` with no issues (`task vet`, `task test`, `task lint`). Functions short: at most 60 lines, 40 statements, complexity 15.
- `kit` holds only what more than one extension (or the template) uses now; an extension never imports another's packages. What one extension alone needs stays in its `internal/`.
- `templates/go-docker` stays a working extension: built and tested with the rest. A change to `kit` that the extensions follow is made in the template too.
- Text files use LF line endings (`.gitattributes`).
- The code is MIT. A dependency needs a licence MIT code can ship, and a line in README's Licences.

### Releases

- A package is made by `task pack` (`rl extension pack`) into `dist/`, which git ignores. The signing key stays outside the repository (README, Signing); never commit a key.
- `run.image` is pinned by digest; the placeholder digest stays until the image is built and pushed.
- A new extension gets a row in README's table and its own README.

## Known limits of this machine

- The 64-bit Go is `C:\Program Files\Go\bin`; put it first on `PATH` and set `GOARCH=amd64` (the Taskfile sets `GOARCH`).
- The Docker engine is not always running; an image build is then untested.
