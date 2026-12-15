# Publishing

The extensions are published as a **static marketplace source**: the smidja marketplace's read routes written out as plain files, signed, served by GitHub Pages and read by smidja explorer with the same client and checks as the marketplace, capped at the level Signed (the marketplace's `docs/decisions/0007-static-sources.md`, `docs/formats.md` §5).

## The first time, in order

1. The [key](#the-key), and its public part in `market/publisher.pub`.
2. Each extension's [image](#the-images) pushed, public, and its digest in `run.image`.
3. `task publish`, then `task pages`, and push `gh-pages` ([Each time](#each-time)).
4. [GitHub Pages](#github-once) switched on for `gh-pages`.
5. The workflow `pages` run by hand from the Actions tab: it passes once the catalogue is there.

The site is data for the app, with a [landing page](#the-landing-page) for a person who opens its address.

## The key

One Ed25519 key signs the packages and the source's documents (the publisher's key; decision 0007 lets one key be both). Make it outside the repository and put its public part here:

```
smidja extension keygen %APPDATA%\smidja\keys\smidja.key      also writes smidja.key.pub, prints the fingerprint
copy %APPDATA%\smidja\keys\smidja.key.pub market\publisher.pub
```

and commit `market/publisher.pub`. Keep `smidja.key` backed up somewhere safe and never in a repository: the app refuses an update signed by another key, and a product pins this key for the source. `market/static.json` names the product (`explorer`), the publisher (`smidja`, whose keys `publish` fills in from `publisher.pub`), what is revoked (`revoked.versions`, `revoked.keys`, each with a `reason` and an `at` time) and `indexTtl`, how long a build stays valid: 30 days.

### Signing a package alone

A package is signed with the publisher's Ed25519 key (`smidja-extensions/docs/distribution.md` §3); the app trusts the key an extension was first installed with and refuses an update signed by another. The key never goes into this repository: keep it in the owner's profile, e.g. `%APPDATA%\smidja\keys\smidja.key`, made once by

```
smidja extension keygen %APPDATA%\smidja\keys\smidja.key      writes the key and smidja.key.pub, prints the fingerprint
```

and give it to `task pack` as `-- -key <file>` or in `SMIDJA_SIGNING_KEY`. Without one the packages are not signed. `smidja` never writes over a package there already; remove the old one from `dist/` first. The same key signs the marketplace source.

## The images

A Docker extension's image lives in GitHub's registry only, as `ghcr.io/smidjaworks/<id>` (no Docker Hub for now); the package holds the manifest, which names the image by digest.

1. Once: `docker login ghcr.io` with a GitHub token that may write packages.
2. Each version: `task image -- <id>`, then `docker push ghcr.io/smidjaworks/<id>:<version>`.
3. The digest the push prints goes into `run.image` in `extension.json`: `ghcr.io/smidjaworks/<id>:<version>@sha256:<digest>`. Commit it.
4. Once per image: make it public (GitHub › the organisation's Packages › the package › Package settings › Change visibility), so the app pulls it without signing in. A new image starts private, and `publish` refuses a private one. To leave an extension out on purpose, give `run.image` the placeholder digest (64 zeros).

## Each time

```
task publish -- -key %APPDATA%\smidja\keys\smidja.key       or set SMIDJA_SIGNING_KEY to the file
task pages
git push origin gh-pages
```

`publish` refuses without the key, with no key in `publisher.pub`, or with a key that is not that one. It checks each extension with `smidja extension check` (and, with `-live`, builds and starts each Go extension and runs the conformance check against it; a failure stops the publish), packs and signs every extension into `dist/packages/` (one whose `run.image` still has the placeholder digest is left out), writes the source with `marketplace static` into `dist/site/`, refuses a file over 100 MB (GitHub Pages's cap per file; a larger package would go in a release instead), and reads the source back from a server on loopback with `mkt catalog -static`: the catalogue and the index, their signatures by the publisher's key, their expiry. An extension with a real digest whose image is not there, not public or not reachable stops the publish, and `dist/site/` is removed: `marketplace static` alone would leave it out of the catalogue and succeed. `dist/` is git-ignored and rebuilt each time. `pages` commits `dist/site` as the whole of the local branch `gh-pages` (a branch of its own history; bytes as they are, the documents being signed) in a temporary worktree; nothing goes to GitHub until you push.

```
dist/site/.nojekyll
dist/site/index.html, assets/                             the landing page
dist/site/v1/key, v1/kinds                                the source's key, the kinds
dist/site/v1/products/explorer/catalog.json, .sig         the catalogue
dist/site/v1/products/explorer/kinds/extension/index.json, .sig
dist/site/v1/packages/<2 hex>/<sha256>.smidja-extension   every package
dist/site/v1/icons/…, v1/items/extension/<name>
```

## What the app shows

Besides the manifest, the marketplace reads two files of each package (its decision 0015): `README.md`, shown on the extension's page (as text: no tables, code blocks or pictures), and the section of `CHANGELOG.md` under the heading naming the version (`## 0.1.0`), shown as the version's release notes on the page and in Updates' What changes. `publish` also tells the source which checks it ran on each release (`product-check`, and `conformance` with `-live`): they go into the configuration `marketplace static` reads (`checks`, written in the temporary copy of `static.json`), and the app lists them under What was checked as the publisher's, beside the source's own (the package, the signature, the manifest). A new version gets its changelog section before it is published.

## The landing page

`index.html` and `assets/` are for people: what the extensions are and how to install one. `publish` writes them from the index it just built, so the page lists what the app is offered. The template and the style are in `tools/ext/landing/`, in the marketplace's layout and smidja explorer's colours (Paper, and Graphite where the system is dark); it runs no script and loads nothing from another site. No product reads it and it is not signed, so a change of the page alone needs no key: with the published source still in `dist/site`, `task landing`, `task pages`, and push.

## The address

The app's source is `https://smidjaworks.github.io/smidja-explorer-extensions/`, with the publisher's public key (`publisher.pub`) pinned. The documents' URLs are host-relative (`/smidja-explorer-extensions/v1/…`), which the app resolves against the document's own address; another path is `task publish -- -base /<path>`.

## GitHub, once

Settings › Pages › Build and deployment: Source "Deploy from a branch", branch `gh-pages`, folder `/ (root)`, after the first `git push origin gh-pages`.

## The expiry

Every document expires `indexTtl` (30 days) after its build, and the app then refuses the source, as it should one whose publisher stopped. Rebuild and push at least every two weeks, before half of it is gone; a release or a revocation is published the same way at once. The workflow `.github/workflows/pages.yml` reads the published catalogue every Monday and fails, which GitHub mails, when it is missing or has less than 15 days left.

## Why it is built here, not in Actions

Building needs `smidja` (smidja explorer's command line) and the marketplace's `mkt`, from repositories this one's Actions cannot reach, and the signing key; so the source is built and signed on the owner's computer and the workflow only checks it. Should building move into Actions once both are reachable, the key would go into a repository secret `SMIDJA_SIGNING_KEY` (Settings › Secrets and variables › Actions › New repository secret, the key file's one line as the value), written by the job to a file in the runner's temporary folder and given to `publish` as `-key`; it is never written into the repository.
