# Working on the extensions

How this repository is laid out, its commands, adding an extension and loading one into smidja explorer. The rules a change follows are in [AGENTS.md](../AGENTS.md); releasing is in [publishing.md](publishing.md).

## The layout

```
extensions/<id>/      one extension, named by its id: extension.json, locales/, icon,
                      its code, its runtime (Dockerfile), its tests, its README, DEVELOPMENT.md and
                      CHANGELOG
kit/                  Go module shared by the Go extensions: protocol (envelope, profile
                      shapes, blocks), texts (locales, served manifest), serve (key,
                      handshake, hooks, errors, the program's run), exttest (schema,
                      calls as the app makes them, the files' checks)
templates/go-docker/  a working extension in Go and Docker to copy: one hook and its tests
tools/ext/            the commands below
market/               the static marketplace source's configuration (static.json) and the
                      publisher's public key (publisher.pub): publishing.md
docs/                 this guide, publishing.md, the README's images
.github/workflows/    test.yml, the tests and lint of every push; pages.yml, a weekly check that
                      the published source is there and fresh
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
                                  -live also runs the conformance check on each Go extension (publishing.md)
task landing                      the source's landing page written anew into dist/site, without a key;
                                  publish writes it too (publishing.md)
task pages                        dist/site committed as the local branch gh-pages (never pushed)
task new    -- <id>               extensions/<id> from templates/go-docker, added to go.work
```

`check`, `pack` and `publish` run `smidja`, smidja explorer's command line: `$SMIDJA`, else `smidja` on `PATH`, else `../smidja-explorer/bin/smidja` (built by `wails3 build` there). The tests' schema checks read `../smidja-extensions/schema/explorer-1.json` (or `SMIDJA_SCHEMA`) and skip with a message without it. `publish` also runs the marketplace's `mkt` and its server's `marketplace static`: `$MKT` and `$MARKETPLACE`, else `mkt` and `marketplace` on `PATH`, else `go run ./smidja-marketplace-cli/cmd/mkt` and `go run ./smidja-marketplace/cmd/marketplace` in `../smidja-marketplace`.

## A new extension

1. `task new -- <id>`: the template copied to `extensions/<id>/` with the id in its manifest, module, `cmd/` and Dockerfile, and the module added to `go.work`.
2. Its manifest, locales, hooks, icon, README, DEVELOPMENT.md and CHANGELOG, as the template's README lists; the rules in [AGENTS.md](../AGENTS.md).
3. `task test -- <id>`, `task lint -- <id>`, `task check -- -live <id>` pass.
4. A row in the [README](../README.md)'s table.
5. Once its image is pushed and `run.image` pinned to its digest, the next `task publish` lists it in the marketplace source; until then `publish` leaves it out and says so. Pushing an image: [publishing.md](publishing.md#the-images).

An extension in another runtime (Node, Python, an `exe`) is a folder under `extensions/` too, with its own tests; `list`, `check`, `pack` and `publish` work on any folder, `test`, `vet` and `lint` on Go modules.

## How smidja explorer loads them

In the app's Extensions tab (Ctrl+Shift+X), Installed › Add:

- **From a folder**: `extensions/<id>/`, left where it is. When its manifest or files change, the app switches it off until you review it again.
- **From a file**: the package `task pack` wrote, picked or dropped on the window; the app checks it, shows the review (permissions, the command it starts, the hosts it declares) and unpacks it into its data folder.
- **From the marketplace** (Discover, not Add): the static source this repository publishes ([publishing.md](publishing.md)), read as the smidja marketplace is read, with this publisher's key pinned.
- **By address**: a tool run by hand on loopback, with the key copied from the extension's settings page into `SMIDJA_KEY`.

A Docker extension is started by the app as `docker run --rm -p 127.0.0.1:{port}:<port> -e SMIDJA_PORT -e SMIDJA_KEY <image>`, with the image pinned by digest. The app pulls an image that is not on the computer yet and never builds one.
