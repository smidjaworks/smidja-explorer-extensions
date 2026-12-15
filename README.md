<p align="center">
  <img src="docs/images/logo.svg" alt="smidja explorer extensions logo: a pixel puzzle piece with a blue one slotting into it" width="96" height="96">
</p>

<h1 align="center">smidja explorer extensions</h1>

<p align="center">
  <b>More for your reference library.</b> Small tools that add to smidja explorer, the Windows file
  explorer built around a library of reference images. Pick the ones you want.
</p>

> **Early development.** The extensions are published, but smidja explorer itself has no release
> yet. The dead link checker has run in the app; the gesture drawing timer passes its tests but has
> not been tried in the app yet.

## The extensions

| | Extension | What it does | Version |
|---|---|---|---|
| <img src="extensions/dead-links/icon.svg" alt="" width="48"> | [**Dead link checker**](extensions/dead-links) | Finds the pictures whose page is gone and tags them `dead link`, so you can look for another copy while you still can | 0.1.1 |
| <img src="extensions/gesture-timer/icon.svg" alt="" width="48"> | [**Gesture drawing timer**](extensions/gesture-timer) | Turns any search into a drawing session: one picture after another, 30 seconds to 5 minutes each | 0.1.1 |

### Dead link checker

Right-click a folder or some pictures and choose **Check links**. It asks every address the
pictures were saved from whether the page is still there, and tags the ones that are gone. A site
that is only down or slow is never counted as dead, and the tags come off again with one undo.

### Gesture drawing timer

Open the **Gesture drawing** tab, type a search such as `tag:figure`, choose the time and how many
pictures, and draw. Pause with Space, skip with the right arrow, and look at everything you drew
from at the end. It contacts no service.

## Your library stays yours

- **Your files are never touched.** No extension here deletes, moves, renames or overwrites one.
- **You choose what each is given.** The app shows the permissions an extension asks for before
  anything runs, and you can change them later.
- **Only on this computer.** The app talks to an extension on `127.0.0.1`, with a key of its own.
- **In a container.** Both run in Docker with no access to your folders: they work on what the app
  sends them. One that contacts websites, as the dead link checker must, says so before you
  install it.

## Get started

You need smidja explorer and [Docker Desktop](https://docs.docker.com/get-docker/), running.

Open **Extensions** in smidja explorer (<kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>X</kbd>),
find the extension under **Discover**, read what it asks for and install it. The app downloads its
image the first time.

To build one from this repository instead, each extension's DEVELOPMENT.md has the steps:
[dead link checker](extensions/dead-links/DEVELOPMENT.md#build-and-run),
[gesture drawing timer](extensions/gesture-timer/DEVELOPMENT.md#build-and-run).

## Make your own

An extension is a small local server, in any language: the app calls it at set moments and draws
what it answers with its own buttons, lists and pictures. Here you start from a working one in Go,
with [Go](https://go.dev/) 1.27 and [Task](https://taskfile.dev):

```
task new -- my-extension      a copy of templates/go-docker, ready to change
task test -- my-extension     its tests
task check -- -live my-extension
                              started and called as the app would call it
```

`task check` needs smidja explorer's command line, `smidja`. The layout, every command and the steps
to a finished extension are in [docs/development.md](docs/development.md).

## Publishing

The extensions are published as a signed, static marketplace source on GitHub Pages, which smidja
explorer reads with the publisher's key pinned. The key, the images and each release are in
[docs/publishing.md](docs/publishing.md).

## Documentation

| Document | Holds |
|---|---|
| [docs/development.md](docs/development.md) | The layout, the commands, a new extension, loading one into the app |
| [docs/publishing.md](docs/publishing.md) | The signing key, the images, the marketplace source on GitHub Pages |
| [templates/go-docker](templates/go-docker/README.md) | The template a new extension starts from |
| [AGENTS.md](AGENTS.md) | The rules an extension and its code follow |

## Licences

[MIT](LICENSE). The programs use only Go's standard library. The tests use [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) (Apache-2.0), [dlclark/regexp2](https://github.com/dlclark/regexp2) (MIT) and `golang.org/x/text` (BSD-3-Clause), through `kit/exttest`; none is in a built program or image. The published page's font is [Geist](https://github.com/vercel/geist-font) (OFL-1.1, `tools/ext/landing/Geist-OFL.txt`).
