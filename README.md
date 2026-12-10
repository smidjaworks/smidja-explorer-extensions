# smidja explorer extensions

Extensions of smidja explorer, the smidja family's file explorer and reference-image library, made by smidja. Each is a small server the app calls over loopback HTTP, following the family's extension protocol and the explorer profile (the `smidja-extensions` repository: `docs/core/`, `docs/profiles/explorer.md`, `schema/explorer-1.json`).

## The extensions

| Folder | Extension | What it does | Runtime |
|---|---|---|---|
| [dead-links](dead-links) | Dead link checker | Checks the addresses the pictures were saved from and tags the pictures whose page is gone with `dead link` | Docker, Go |

## Dead link checker

Check links, on a folder or on picked files, asks every address of the files' sources (the settled posts, the address saved from, the sidecars' posts) whether it is still there: a HEAD request (a one-byte GET when HEAD is refused), four at a time and two at most on one host, 10 seconds an address, up to five redirects. **Dead** is 404, 410, a site name that does not resolve, or a refused connection; a 5xx, a timeout or any other failure is **could not check**, never dead. Answers are kept for 15 minutes, so the app's next call for the rest of a folder does not ask an address twice.

The app gives the files with their sources (`file.sources`), at most the command's `max` (100) a call: picked files in one call, a folder's files in batches, each call naming its `batch` (`run`, `index` of `count`), under one Queue line (the explorer profile's §5.2). The tool runs in a container and does not call `rl`. It streams its progress as ndjson lines, then answers:

- by default (milestone M1), each batch the tag `dead link` on its files with a dead address (the batches are one step of undo in the app), and the last batch a toast with the counts of the whole run;
- with `DEAD_LINKS_DIALOG=1` (M1b, once the app draws dialogs), the last batch a dialog listing the whole run's dead links (the first 100) with their pictures, with Tag them and Close; earlier batches answer nothing.

The tool keeps a run's totals in memory by its `run` for an hour; restarted between two batches, its last toast counts only what it saw since. The manifest declares the tag `dead link` (kind `meta`) in `tags`, so the app makes it on first use, and says `declaresSourceHosts`: it contacts the sites named in the files' sources.

### Build and run

Go 1.27 for the tests; Docker for the image.

```
cd dead-links
go test ./...                               the tests; the schema checks need ../../smidja-extensions
docker build -t smidja/dead-links:0.1.0 .   the image
docker run --rm -p 127.0.0.1:8080:8080 -e SMIDJA_KEY=<key> smidja/dead-links:0.1.0
```

| Variable | Meaning |
|---|---|
| `SMIDJA_KEY` | Required. The app's key; every request without it is refused (401) |
| `SMIDJA_PORT` | The port inside the container, default 8080 |
| `DEAD_LINKS_DIALOG` | `1` answers with the dialog (M1b) instead of the tags and a toast |
| `DEAD_LINKS_HOST` | The address to listen on, default `0.0.0.0` (inside the container; Docker publishes it only on the host's `127.0.0.1`) |
| `SMIDJA_SCHEMA` | For the tests: the path of `explorer-1.json`, when `smidja-extensions` is not beside this repository |

The manifest's `run.image` is pinned by digest, as the schema requires; `extension.json` holds a placeholder digest until the image is built and pushed, when the release writes the real one.

### Add it to smidja explorer

1. Build the image (above), and put its digest in `extension.json`'s `run.image`.
2. In smidja explorer, Settings › Extensions › Add from folder, and pick `dead-links/`. The app shows what it asks for and the command it will start (`docker run --rm -p 127.0.0.1:{port}:8080 -e SMIDJA_KEY <image>`); grant the permissions.
3. Right-click a folder › Extensions › Dead link checker › Check links. The Queue shows the progress.

For a tool run by hand instead, Add by address `http://127.0.0.1:8080` and copy the extension's key from its settings page into `SMIDJA_KEY`.

## Licences

MIT ([LICENSE](LICENSE)). The programs use only Go's standard library. The tests use [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) (Apache-2.0), [dlclark/regexp2](https://github.com/dlclark/regexp2) (MIT) and `golang.org/x/text` (BSD-3-Clause); none is in a built program or image.
