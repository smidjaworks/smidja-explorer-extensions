# Go in Docker template

The starting point of a new extension in Go that runs in Docker: a server behind the app's key with one hook point, `files.command`, whose command Count files answers a toast with the number of files given, and its tests. It is built and tested with the rest of the repository, so it stays working.

Make a new extension from it at the repository's root:

```
task new -- <id>
```

That copies this folder to `extensions/<id>/`, puts `<id>` wherever this folder says `go-docker-template` (the manifest, the module, `cmd/`, the Dockerfile) and adds the module to `go.work`. Then:

1. `extension.json`: the permissions, hook points, commands and places it needs (the explorer profile, `smidja-extensions/docs/profiles/explorer.md`); its texts as `%key%`.
2. `locales/en.json` and `locales/cs.json`: the same keys in both; keep the `error.*` keys, which the kit's server answers with.
3. `internal/hook/`: the hook points; `serve.Hook` is one call, `serve.Fail` an error in the protocol's shape.
4. `icon.svg`: square, no script, no outside reference.
5. `CHANGELOG.md`: a section per version under a heading naming it (`## 0.1.0`), what changed in it, at most 4 KiB; the app shows it on Updates (the test `TestDocs` checks the manifest's version has one).
6. A row in the root README's table, and the two documents, shaped as those of `extensions/dead-links/`: this README rewritten for the person who uses the extension (no table and no code block: the app does not draw them), and a `DEVELOPMENT.md` with how it works and the sections below, Build and run (with its variables) and Add it to smidja explorer.

## Build and run

In the copy, from the repository's root (`go-docker-template` here reads as the new id there):

```
task test                                          every module's tests
task image -- go-docker-template                   the image (Docker)
docker run --rm -p 127.0.0.1:8080:8080 -e SMIDJA_KEY=<key> ghcr.io/smidjaworks/go-docker-template:0.1.0
```

| Variable | Meaning |
|---|---|
| `SMIDJA_KEY` | Required. The app's key; every request without it is refused (401) |
| `SMIDJA_PORT` | The port, default 8080 |
| `SMIDJA_HOST` | The address to listen on, default `127.0.0.1`; the image sets `0.0.0.0` (inside the container; Docker publishes it only on the host's `127.0.0.1`) |

## Add it to smidja explorer

1. Build the image (above), and put its digest in `extension.json`'s `run.image`; until then `task publish` leaves the extension out of the marketplace source.
2. In smidja explorer, open Extensions (Ctrl+Shift+X) › Installed › Add › From a folder…, and pick the extension's folder; or From a file…, and pick the package `task pack -- <id>` wrote in `dist/`. Grant the permissions it shows.
3. Pick some files, right-click them › Extensions › the extension's name › Count files.

For a tool run by hand instead, choose By address… and give `http://127.0.0.1:8080` and copy the extension's key from its settings page into `SMIDJA_KEY`.
