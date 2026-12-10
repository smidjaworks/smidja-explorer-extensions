# smidja explorer extensions

Extensions of smidja explorer, the smidja family's file explorer and reference-image library, made by smidja: every one of them, one folder each. Each is a small server the app calls over loopback HTTP, following the family's extension protocol and the explorer profile (the `smidja-extensions` repository beside this one: `docs/core/`, `docs/profiles/explorer.md`, `schema/explorer-1.json`). The samples of the spec (source lookup, the rule engine) stay there.

## The extensions

| Id | Extension | What it does | Runtime | Status |
|---|---|---|---|---|
| [dead-links](extensions/dead-links) | Dead link checker | Checks the addresses the pictures were saved from and tags the pictures whose page is gone with `dead link` | Docker, Go | 0.1.0, milestone M1; the image not yet published |

## The layout

```
extensions/<id>/      one extension, named by its id: extension.json, locales/, icon,
                      its code, its runtime (Dockerfile), its tests, its README
kit/                  Go module shared by the Go extensions: protocol (envelope, profile
                      shapes, blocks), texts (locales, served manifest), serve (key,
                      handshake, hooks, errors, the program's run), exttest (schema,
                      calls as the app makes them, the files' checks)
templates/go-docker/  a working extension in Go and Docker to copy: one hook and its tests
tools/ext/            the commands below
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
task check  [-- <id>...]          rl extension check on each folder: the manifest as the app checks it
task check  -- -live [<id>...]    also builds each Go extension, starts it on 127.0.0.1 with a fresh
                                  key and runs the conformance check against it, then stops it
task check  -- -address http://127.0.0.1:8080 -key <key> <id>
                                  the conformance check against a tool run by hand (e.g. in Docker)
task pack   [-- [-key <file>] [<id>...]]
                                  rl extension pack of each into dist/<id>-<version>.smidja-extension
task new    -- <id>               extensions/<id> from templates/go-docker, added to go.work
```

`check` and `pack` run smidja explorer's own `rl`: `$RL`, else `rl` on `PATH`, else `../file-explorer/bin/rl` (built by `wails3 build` there). The tests' schema checks read `../smidja-extensions/schema/explorer-1.json` (or `SMIDJA_SCHEMA`) and skip with a message without it.

### Signing

A package is signed with the publisher's Ed25519 key (`smidja-extensions/docs/distribution.md` §3); the app trusts the key an extension was first installed with and refuses an update signed by another. The key never goes into this repository: keep it in the owner's profile, e.g. `%APPDATA%\smidja\keys\smidja.key`, made once by

```
rl extension keygen %APPDATA%\smidja\keys\smidja.key      writes the key and smidja.key.pub, prints the fingerprint
```

and give it to `task pack` as `-- -key <file>` or in `SMIDJA_SIGNING_KEY`. Without one the packages are not signed. `rl` never writes over a package there already; remove the old one from `dist/` first.

## A new extension

1. `task new -- <id>`: the template copied to `extensions/<id>/` with the id in its manifest, module, `cmd/` and Dockerfile, and the module added to `go.work`.
2. Its manifest, locales, hooks, icon and README, as the template's README lists; the rules in [AGENTS.md](AGENTS.md).
3. `task test -- <id>`, `task lint -- <id>`, `task check -- -live <id>` pass.
4. A row in the table above.

An extension in another runtime (Node, Python, an `exe`) is a folder under `extensions/` too, with its own tests; `list`, `check` and `pack` work on any folder, `test`, `vet` and `lint` on Go modules.

## How smidja explorer loads them

- **From a folder** (developer mode): Settings › Extensions › Add › From a folder, picking `extensions/<id>/`; the app reloads it when it changes.
- **From a file**: the package `task pack` wrote, opened, dropped on the window or double-clicked; the app checks it, shows the review (permissions, the command it starts, the hosts it declares) and unpacks it into its data folder.
- **By address**: a tool run by hand on loopback, with the key copied from the extension's settings page into `SMIDJA_KEY`.

A Docker extension is started by the app as `docker run --rm -p 127.0.0.1:{port}:<port> -e SMIDJA_PORT -e SMIDJA_KEY <image>`, with the image pinned by digest; the app never builds or pulls an image itself.

## Licences

MIT ([LICENSE](LICENSE)). The programs use only Go's standard library. The tests use [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) (Apache-2.0), [dlclark/regexp2](https://github.com/dlclark/regexp2) (MIT) and `golang.org/x/text` (BSD-3-Clause), through `kit/exttest`; none is in a built program or image.
