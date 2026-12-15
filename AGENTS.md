# Agent guide

smidja explorer's extensions, every one of them, one folder each under `extensions/`. The protocol, the explorer profile and the schema are in the `smidja-extensions` repository beside this one: read `docs/core/protocol.md`, `docs/core/hooks.md`, `docs/core/manifest.md`, `docs/core/trust.md`, `docs/profiles/explorer.md` and `docs/distribution.md` before changing an extension, and do not edit that repository from here. The layout and the commands are in [docs/development.md](docs/development.md).

## Rules

### An extension

- **One folder per extension**, `extensions/<id>/`, named by its `id`, self-contained. Each holds:
  - `extension.json`, valid against `schema/explorer-1.json`; its texts as `%key%`;
  - `locales/en.json` (required) and `locales/cs.json`, the same keys in both, Czech written properly; the tool's own sentences come from them too, in the request's `language`;
  - its runtime: a `Dockerfile` (with `Dockerfile.dockerignore`, the build context being the root) for `docker`, or what its `run` names. Go is not a runtime: a Go tool ships as an `exe` or an image (manifest §4);
  - its own tests, which validate the served manifest, every reply and every progress line against the family schema (`kit/exttest`), skipping with a message when the schema file is absent;
  - its `README.md`, for the person who uses it, shaped as `extensions/dead-links/README.md`: the icon, what it does, how to use it, what it asks for, how to get it. The marketplace lists it (UTF-8, at most 128 KiB) and the app draws it with headings, lists, paragraphs, bold and italic alone: no table, no code block, no quote, and a list item on one line;
  - its `DEVELOPMENT.md`: how it works inside, its variables, how to build, run and add it;
  - its `CHANGELOG.md`: a section per version under a heading naming it (`## 0.2.0`), what changed, at most 4 KiB: the release notes the marketplace lists and the app shows on Updates. A new version gets its section in the same change (the kit's `CheckDocs` test fails without it).
- **The checks pass**: its tests, `task lint`, and smidja explorer's conformance check (`task check -- -live <id>`, or `-address` for a tool run by hand; hooks §9).
- **Loopback only**: a tool serves plain HTTP for the app on loopback; in Docker it listens inside the container and the app publishes it only on the host's `127.0.0.1`. The image needs no mounts, no host network, no privileges (manifest §4).
- A tool checks `X-Smidja-Key` on every request (`checksKey: true`) and never logs the key.
- Errors in the protocol's shape: HTTP 200 with `{"protocol": 1, "error": {"code", "message"}}`, the message in the request's language, at most 500 characters; `unsupported` for a hook point not served, `invalid` for a request not understood.
- **Never the owner's files**: a tool never deletes, moves, renames or writes over a file of the owner's, and changes nothing of the app's; it acts only through what its replies ask (tags, a toast, a view), within the permissions granted (trust §5).
- It asks only for the permissions it uses; the served manifest asks for nothing more than the file. A tool that contacts services names them in `declaresHosts` (and says `declaresSourceHosts` when it contacts the sites in the files' sources).
- It installs and fetches nothing to run: a package is complete; something missing is answered `unavailable` with `needs` on the handshake (manifest §4, distribution §9).
- A tool in Docker cannot call `smidja`: it works on what the app sends.

### Code

- An extension in Go is its own module (`smidja.app/extensions/<id>`) in `go.work`, reaching `kit` by `replace smidja.app/extensions/kit => ../../kit`; standard library in the program. `gofmt -l .` empty, `go vet ./...`, `go test ./...` and `golangci-lint run ./...` with no issues (`task vet`, `task test`, `task lint`). Functions short: at most 60 lines, 40 statements, complexity 15.
- `kit` holds only what more than one extension (or the template) uses now; an extension never imports another's packages. What one extension alone needs stays in its `internal/`.
- `templates/go-docker` stays a working extension: built and tested with the rest. A change to `kit` that the extensions follow is made in the template too.
- Text files use LF line endings (`.gitattributes`).
- The code is MIT. A dependency needs a licence MIT code can ship, and a line in README's Licences.

### Releases

- A package is made by `task pack` (`smidja extension pack`) into `dist/`, which git ignores. The signing key stays outside the repository (docs/publishing.md); never commit a key.
- `run.image` is pinned by digest; the placeholder digest stays until the image is built and pushed. `publish` leaves such an extension out.

### Publishing

- The extensions reach the app's marketplace as a **static source** (the marketplace's decision 0007): `task publish` (check, pack and sign every extension, `marketplace static` into `dist/site/`, read back with `mkt catalog -static`), `task pages` (commit `dist/site` to the local `gh-pages`), then the owner pushes `gh-pages`. [docs/publishing.md](docs/publishing.md).
- **Never push, never change anything on GitHub** (branches, Pages, secrets, releases) unless the owner asks; `task pages` only commits locally. Never run `publish` with the owner's key: try it with a throwaway key made in a temporary folder and a throwaway `market/publisher.pub`, and restore the file and delete the key after.
- `market/publisher.pub` holds only public keys; `market/static.json` is the source's configuration (`products`, `indexTtl`, the one publisher with `keys: []`, which `publish` fills from `publisher.pub`, and `revoked`). A key is replaced by adding the new one to `publisher.pub` and, once nothing signed by the old one is published, revoking the old one in `revoked.keys`; a bad release is listed in `revoked.versions` with a reason and a time. Edits to either file are published by the next `publish`.
- The source is signed by the publisher's key; it claims no level above Signed (the app refuses more). It expires `indexTtl` (30 days) after its build: rebuilt at least every two weeks. `.github/workflows/pages.yml` only checks the published catalogue's presence and expiry; it builds and signs nothing, and the signing key is never in GitHub nor in this repository.
- No published file over 100 MB (GitHub Pages's cap); `publish` refuses one.
- A new extension gets a row in README's table, its own README and its DEVELOPMENT.md.

### Design

- **A design is a Claude artifact first.** Anything a person looks at (the landing page, an extension's panel or canvas component, a logo or icon), new or visibly changed, is first published as a private Claude artifact and its link given to the owner. Only once the owner approves it there is it built in the repository, committed and published. A fix that changes nothing visible needs none.
- A later round updates the same artifact (same link), not a new one. What is built follows the approved artifact; where it must differ, update the artifact too.
- It takes the family's look: the marketplace's layout, smidja explorer's colours and type (its design system, Atelier Paper), light and dark, and a narrow screen.
- The artifacts: the landing page (`tools/ext/landing/`), https://claude.ai/artifact/KpgJ4FyNrTZKYm12s85UFh.

## Known limits of this machine

- The 64-bit Go is `C:\Program Files\Go\bin`; put it first on `PATH` and set `GOARCH=amd64` (the Taskfile sets `GOARCH`).
- The Docker engine is not always running; an image build is then untested.
