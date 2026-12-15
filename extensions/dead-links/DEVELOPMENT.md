# Working on the dead link checker

How it works inside, its variables, and how to build, run and add it. What it is for is in the [README](README.md). Go, runs in Docker.

## How it works

Check links, on a folder or on picked files, asks every address of the files' sources (the settled posts, the address saved from, the sidecars' posts) whether it is still there: a HEAD request (then a one-byte GET when HEAD is refused or finds nothing), four at a time and two at most on one host, 10 seconds an address, up to five redirects. **Dead** is 404, 410, a site name that does not resolve, or a refused connection; a 5xx, a timeout or any other failure is **could not check**, never dead. So is an address of this computer (`localhost`), which the container cannot reach, and one of the home network that does not answer. Answers are kept for 15 minutes, so the app's next call for the rest of a folder does not ask an address twice.

The app gives the files with their sources (`file.sources`), at most the command's `max` (100) a call: picked files in one call, a folder's files in batches, each call naming its `batch` (`run`, `index` of `count`), under one Queue line (the explorer profile's §5.2). The tool runs in a container and does not call `smidja`. It streams its progress as ndjson lines, then answers:

- by default (milestone M1), each batch the tag `dead link` on its files with a dead address (the batches are one step of undo in the app), and the last batch a toast with the counts of the whole run;
- with `DEAD_LINKS_DIALOG=1` (M1b, once the app draws dialogs), the last batch a dialog listing the whole run's dead links (the first 100) with their pictures, with Tag them and Close; earlier batches answer nothing.

The tool keeps a run's totals in memory by its `run` for an hour; restarted between two batches, its last toast counts only what it saw since. The manifest declares the tag `dead link` (kind `meta`) in `tags`, so the app makes it on first use, and says `declaresSourceHosts`: it contacts the sites named in the files' sources.

## Build and run

Go 1.27 for the tests; Docker for the image. From the repository's root:

```
task test -- dead-links                       the tests; the schema checks need ../smidja-extensions
task image -- dead-links                      the image, ghcr.io/smidjaworks/dead-links:0.1.1
docker run --rm -p 127.0.0.1:8080:8080 -e SMIDJA_KEY=<key> ghcr.io/smidjaworks/dead-links:0.1.1
```

`task image` runs `docker build -f extensions/dead-links/Dockerfile -t ghcr.io/smidjaworks/dead-links:0.1.1 .` at the root: the image needs `kit/` beside the extension.

| Variable | Meaning |
|---|---|
| `SMIDJA_KEY` | Required. The app's key; every request without it is refused (401) |
| `SMIDJA_PORT` | The port inside the container, default 8080 |
| `DEAD_LINKS_DIALOG` | `1` answers with the dialog (M1b) instead of the tags and a toast |
| `DEAD_LINKS_CONTAINER` | `1`, which the image sets, says the tool runs in a container: addresses of this computer are not asked |
| `DEAD_LINKS_HOST` | The address to listen on, default `SMIDJA_HOST`, else `127.0.0.1`; the image sets `SMIDJA_HOST=0.0.0.0` (inside the container; Docker publishes it only on the host's `127.0.0.1`) |
| `SMIDJA_SCHEMA` | For the tests: the path of `explorer-1.json`, when `smidja-extensions` is not beside this repository |

The manifest's `run.image` is pinned by digest, as the schema requires: the digest of the image pushed to GitHub's registry. An image you build yourself has another.

## Add it to smidja explorer

1. For an image you built yourself (above), put its digest in `extension.json`'s `run.image`; otherwise the app pulls the published one.
2. In smidja explorer, open Extensions (Ctrl+Shift+X) › Installed › Add › From a folder…, and pick `extensions/dead-links/`; or From a file…, and pick the package `task pack -- dead-links` wrote in `dist/`. The app shows what it asks for and the command it will start (`docker run --rm -p 127.0.0.1:{port}:8080 -e SMIDJA_KEY <image>`); grant the permissions.
3. Right-click a folder › Extensions › Dead link checker › Check links. The Queue shows the progress.

For a tool run by hand instead, choose By address… and give `http://127.0.0.1:8080` and copy the extension's key from its settings page into `SMIDJA_KEY`.
