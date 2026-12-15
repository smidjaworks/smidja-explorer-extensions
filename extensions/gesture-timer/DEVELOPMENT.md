# Working on the gesture drawing timer

How it works inside, its variables, and how to build, run and add it. What it is for is in the [README](README.md). Go, runs in Docker; its timer is a canvas component of its own (`ui/timer/`), which the app draws in a closed frame.

## How it works

It adds a tool tab, Gesture drawing. The tab starts with the session's settings: the pictures (a search of the library, such as `tag:figure`; empty takes the newest pictures), the time for each, and how many (1 to 200; the component reads the search 100 at a time until it has them). Start answers with the timer. The component asks the app for the pictures the search finds (`library.read`) and for each one's preview (`file.preview`), shows it and counts down; Pause, Skip and End the session are its own buttons, Space pauses and the right arrow skips while the focus is in the frame (Escape gives the focus back to the tab), and a click on the picture opens it in the viewer. At the end it says so in a toast and the tab shows the pictures drawn, to open one again.

The tool itself reads nothing of the library and contacts no service: it answers the views (`view`, `action`), and the component reaches the app only through the canvas bridge, which checks each call against the permissions granted (`smidja-extensions/docs/core/canvas.md`). The component is one document with its script and style inline; it loads nothing from outside its frame, which has no network. Its words come from `locales/` with the view, in the app's language. A picture the app does not give (held back by the privacy rules, outside the extension's folders) is passed over.

## Build and run

Go 1.27 for the tests; Docker for the image. From the repository's root:

```
task test -- gesture-timer                    the tests; the schema checks need ../smidja-extensions
task image -- gesture-timer                   the image, ghcr.io/smidjaworks/gesture-timer:0.1.1
docker run --rm -p 127.0.0.1:8080:8080 -e SMIDJA_KEY=<key> ghcr.io/smidjaworks/gesture-timer:0.1.1
```

Without Docker, the same program runs by hand: `go run ./extensions/gesture-timer/cmd/gesture-timer` with `SMIDJA_KEY` set.

| Variable | Meaning |
|---|---|
| `SMIDJA_KEY` | Required. The app's key; every request without it is refused (401) |
| `SMIDJA_PORT` | The port, default 8080 |
| `SMIDJA_HOST` | The address to listen on, default `127.0.0.1`; the image sets `0.0.0.0` (inside the container; Docker publishes it only on the host's `127.0.0.1`) |
| `SMIDJA_SCHEMA` | For the tests: the path of `explorer-1.json`, when `smidja-extensions` is not beside this repository |

The manifest's `run.image` is pinned by digest, as the schema requires: the digest of the image pushed to GitHub's registry. An image you build yourself has another.

## Add it to smidja explorer

The component is served from the extension's folder, so the extension is added from its folder or its package, not by address (an extension added by address has no folder, and the app then does not draw the timer).

1. For an image you built yourself (above), put its digest in `extension.json`'s `run.image`; otherwise the app pulls the published one.
2. In smidja explorer, open Extensions (Ctrl+Shift+X) › Installed › Add › From a folder…, and pick `extensions/gesture-timer/`; or From a file…, and pick the package `task pack -- gesture-timer` wrote in `dist/`. Grant the permissions it shows: Search the library, A preview, and its tab.
3. Open the tab Gesture drawing from the extension's page (or the command palette), set the session and press Start.
