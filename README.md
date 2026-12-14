# smidja explorer extensions

Extensions of smidja explorer, the smidja family's file explorer and reference-image library, made by smidja: every one of them, one folder each. Each is a small server the app calls over loopback HTTP, following the family's extension protocol and the explorer profile (the `smidja-extensions` repository beside this one: `docs/core/`, `docs/profiles/explorer.md`, `schema/explorer-1.json`). The samples of the spec (source lookup, the rule engine) stay there.

## The extensions

| Id | Extension | What it does | Runtime | Status |
|---|---|---|---|---|
| [dead-links](extensions/dead-links) | Dead link checker | Checks the addresses the pictures were saved from and tags the pictures whose page is gone with `dead link` | Docker, Go | 0.1.0, milestone M1; the image not yet published |
| [gesture-timer](extensions/gesture-timer) | Gesture drawing timer | Shows pictures from a search one after another for 30 seconds to 5 minutes, in a tool tab with a timer of its own (a canvas component) | Docker, Go | 0.1.0, milestone M5; the image not yet published; not yet run in the app |

## The layout

```
extensions/<id>/      one extension, named by its id: extension.json, locales/, icon,
                      its code, its runtime (Dockerfile), its tests, its README and CHANGELOG
kit/                  Go module shared by the Go extensions: protocol (envelope, profile
                      shapes, blocks), texts (locales, served manifest), serve (key,
                      handshake, hooks, errors, the program's run), exttest (schema,
                      calls as the app makes them, the files' checks)
templates/go-docker/  a working extension in Go and Docker to copy: one hook and its tests
tools/ext/            the commands below
market/               the static marketplace source's configuration (static.json) and the
                      publisher's public key (publisher.pub): Publishing, below
.github/workflows/    pages.yml, a weekly check that the published source is there and fresh
go.work               every Go module: kit, tools, the template, each extension
Taskfile.yml          the entry point
.golangci.yml         the lint rules of every module
```

Each Go extension is its own module (`smidja.app/extensions/<id>`), so it carries only its own dependencies and is packed and versioned alone; it reaches `kit` through a `replace ../../kit` in its `go.mod`, which also works without the workspace (the Docker build), and `go.work` ties all modules together for an editor and for the tools. `kit` holds only what more than one extension uses now.

## Commands

From the root, with Go 1.27 (64-bit) and [Task](https://taskfile.dev); without Task, `go run ./tools/ext <command>` does the same.

```
task list                         the extensions: id, version, runtime, name
task test   [-- <id>...]          go test ./... in every module, or those of the ids
task vet    [-- <id>...]          gofmt -l and go vet ./...
task lint   [-- <id>...]          golangci-lint run ./... (v2.15)
task fmt    [-- <id>...]          golangci-lint fmt ./... (gofmt, goimports)
task image  [-- <id>...]          docker build of each image (Docker's engine running)
task check  [-- <id>...]          smidja extension check on each folder: the manifest as the app checks it
task check  -- -live [<id>...]    also builds each Go extension, starts it on 127.0.0.1 with a fresh
                                  key and runs the conformance check against it, then stops it
task check  -- -address http://127.0.0.1:8080 -key <key> <id>
                                  the conformance check against a tool run by hand (e.g. in Docker)
task pack   [-- [-key <file>] [<id>...]]
                                  smidja extension pack of each into dist/<id>-<version>.smidja-extension
task publish [-- -key <file>] [-- -live]
                                  every extension checked, packed and signed, then the static
                                  marketplace source in dist/site, read back as the app reads it;
                                  -live also runs the conformance check on each Go extension (Publishing)
task pages                        dist/site committed as the local branch gh-pages (never pushed)
task new    -- <id>               extensions/<id> from templates/go-docker, added to go.work
```

`check`, `pack` and `publish` run `smidja`, smidja explorer's command line: `$SMIDJA`, else `smidja` on `PATH`, else `../smidja-explorer/bin/smidja` (built by `wails3 build` there). The tests' schema checks read `../smidja-extensions/schema/explorer-1.json` (or `SMIDJA_SCHEMA`) and skip with a message without it. `publish` also runs the marketplace's `mkt` and its server's `marketplace static`: `$MKT` and `$MARKETPLACE`, else `mkt` and `marketplace` on `PATH`, else `go run ./smidja-marketplace-cli/cmd/mkt` and `go run ./smidja-marketplace/cmd/marketplace` in `../smidja-marketplace`.

### Signing

A package is signed with the publisher's Ed25519 key (`smidja-extensions/docs/distribution.md` §3); the app trusts the key an extension was first installed with and refuses an update signed by another. The key never goes into this repository: keep it in the owner's profile, e.g. `%APPDATA%\smidja\keys\smidja.key`, made once by

```
smidja extension keygen %APPDATA%\smidja\keys\smidja.key      writes the key and smidja.key.pub, prints the fingerprint
```

and give it to `task pack` as `-- -key <file>` or in `SMIDJA_SIGNING_KEY`. Without one the packages are not signed. `smidja` never writes over a package there already; remove the old one from `dist/` first. The same key signs the marketplace source (Publishing).

## A new extension

1. `task new -- <id>`: the template copied to `extensions/<id>/` with the id in its manifest, module, `cmd/` and Dockerfile, and the module added to `go.work`.
2. Its manifest, locales, hooks, icon, README and CHANGELOG, as the template's README lists; the rules in [AGENTS.md](AGENTS.md).
3. `task test -- <id>`, `task lint -- <id>`, `task check -- -live <id>` pass.
4. A row in the table above.
5. Once its image is pushed and `run.image` pinned to its digest, the next `task publish` lists it in the marketplace source; until then `publish` leaves it out and says so.

   Images live in GitHub's registry only, as `ghcr.io/smidjaworks/<id>` (no Docker Hub for now). Once: `docker login ghcr.io` with a GitHub token that may write packages. Each version: `task image -- <id>`, `docker push ghcr.io/smidjaworks/<id>:<version>`, the digest the push prints into `run.image` (`ghcr.io/smidjaworks/<id>:<version>@sha256:<digest>`), and the package made public once (GitHub › the organisation's Packages › the package › Package settings › Change visibility), so the app pulls it without signing in.

An extension in another runtime (Node, Python, an `exe`) is a folder under `extensions/` too, with its own tests; `list`, `check`, `pack` and `publish` work on any folder, `test`, `vet` and `lint` on Go modules.

## Publishing

The extensions are published as a **static marketplace source**: the smidja marketplace's read routes written out as plain files, signed, served by GitHub Pages and read by smidja explorer with the same client and checks as the marketplace, capped at the level Signed (the marketplace's `docs/decisions/0007-static-sources.md`, `docs/formats.md` §5).

**Once: the key.** One Ed25519 key signs the packages and the source's documents (the publisher's key; decision 0007 lets one key be both). Make it outside the repository and put its public part here:

```
smidja extension keygen %APPDATA%\smidja\keys\smidja.key      also writes smidja.key.pub, prints the fingerprint
copy %APPDATA%\smidja\keys\smidja.key.pub market\publisher.pub
```

and commit `market/publisher.pub`. Keep `smidja.key` backed up somewhere safe and never in a repository: the app refuses an update signed by another key, and a product pins this key for the source. `market/static.json` names the product (`explorer`), the publisher (`smidja`, whose keys `publish` fills in from `publisher.pub`), what is revoked (`revoked.versions`, `revoked.keys`, each with a `reason` and an `at` time) and `indexTtl`, how long a build stays valid: 30 days.

**Each time:**

```
task publish -- -key %APPDATA%\smidja\keys\smidja.key       or set SMIDJA_SIGNING_KEY to the file
task pages
git push origin gh-pages
```

`publish` refuses without the key, with no key in `publisher.pub`, or with a key that is not that one. It checks each extension with `smidja extension check` (and, with `-live`, builds and starts each Go extension and runs the conformance check against it; a failure stops the publish), packs and signs every extension into `dist/packages/` (one whose `run.image` still has the placeholder digest is left out), writes the source with `marketplace static` into `dist/site/`, refuses a file over 100 MB (GitHub Pages's cap per file; a larger package would go in a release instead), and reads the source back from a server on loopback with `mkt catalog -static`: the catalogue and the index, their signatures by the publisher's key, their expiry. `dist/` is git-ignored and rebuilt each time. `pages` commits `dist/site` as the whole of the local branch `gh-pages` (a branch of its own history; bytes as they are, the documents being signed) in a temporary worktree; nothing goes to GitHub until you push.

```
dist/site/.nojekyll
dist/site/v1/key, v1/kinds                                the source's key, the kinds
dist/site/v1/products/explorer/catalog.json, .sig         the catalogue
dist/site/v1/products/explorer/kinds/extension/index.json, .sig
dist/site/v1/packages/<2 hex>/<sha256>.smidja-extension   every package
dist/site/v1/icons/…, v1/items/extension/<name>
```

**What the app shows.** Besides the manifest, the marketplace reads two files of each package (its decision 0015): `README.md`, shown on the extension's page, and the section of `CHANGELOG.md` under the heading naming the version (`## 0.1.0`), shown as the version's release notes on the page and in Updates' What changes. `publish` also tells the source which checks it ran on each release (`product-check`, and `conformance` with `-live`): they go into the configuration `marketplace static` reads (`checks`, written in the temporary copy of `static.json`), and the app lists them under What was checked as the publisher's, beside the source's own (the package, the signature, the manifest). A new version gets its changelog section before it is published.

**The address.** The app's source is `https://smidjaworks.github.io/smidja-explorer-extensions/`, with the publisher's public key (`publisher.pub`) pinned. The documents' URLs are host-relative (`/smidja-explorer-extensions/v1/…`), which the app resolves against the document's own address; another path is `task publish -- -base /<path>`.

**GitHub, once.** Settings › Pages › Build and deployment: Source "Deploy from a branch", branch `gh-pages`, folder `/ (root)`, after the first `git push origin gh-pages`.

**The expiry.** Every document expires `indexTtl` (30 days) after its build, and the app then refuses the source, as it should one whose publisher stopped. Rebuild and push at least every two weeks, before half of it is gone; a release or a revocation is published the same way at once. The workflow `.github/workflows/pages.yml` reads the published catalogue every Monday and fails, which GitHub mails, when it is missing or has less than 15 days left.

**Why it is built here, not in Actions.** Building needs `smidja` (smidja explorer's command line) and the marketplace's `mkt`, from repositories this one's Actions cannot reach, and the signing key; so the source is built and signed on the owner's computer and the workflow only checks it. Should building move into Actions once both are reachable, the key would go into a repository secret `SMIDJA_SIGNING_KEY` (Settings › Secrets and variables › Actions › New repository secret, the key file's one line as the value), written by the job to a file in the runner's temporary folder and given to `publish` as `-key`; it is never written into the repository.

## How smidja explorer loads them

- **From a folder** (developer mode): Settings › Extensions › Add › From a folder, picking `extensions/<id>/`; the app reloads it when it changes.
- **From a file**: the package `task pack` wrote, opened, dropped on the window or double-clicked; the app checks it, shows the review (permissions, the command it starts, the hosts it declares) and unpacks it into its data folder.
- **From the marketplace**: the static source this repository publishes (Publishing, above), read as the smidja marketplace is read, with this publisher's key pinned.
- **By address**: a tool run by hand on loopback, with the key copied from the extension's settings page into `SMIDJA_KEY`.

A Docker extension is started by the app as `docker run --rm -p 127.0.0.1:{port}:<port> -e SMIDJA_PORT -e SMIDJA_KEY <image>`, with the image pinned by digest; the app never builds or pulls an image itself.

## Licences

MIT ([LICENSE](LICENSE)). The programs use only Go's standard library. The tests use [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) (Apache-2.0), [dlclark/regexp2](https://github.com/dlclark/regexp2) (MIT) and `golang.org/x/text` (BSD-3-Clause), through `kit/exttest`; none is in a built program or image.
