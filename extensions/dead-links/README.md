<p align="center">
  <img src="icon.svg" alt="" width="96" height="96">
</p>

<h1 align="center">Dead link checker</h1>

<p align="center">
  <b>Find the pictures whose page is gone.</b> While another copy can still be found.
</p>

Posts get deleted, accounts close and sites shut down. This extension for smidja explorer asks the pages your pictures were saved from whether they are still there, and tags the pictures whose page is gone with `dead link`.

## What it does

- **Checks a folder or a few pictures**: every address a picture came from, such as its post, the page it was saved from and the address in its download record.
- **Tags, and nothing else**: a picture with a dead address gets the tag `dead link`. Your files are never changed, and one undo takes the tags off again.
- **Does not guess**: a site that reports an error, is slow or never answers counts as could not check, not as dead.
- **Goes easy on the sites**: a few addresses at a time, and no more than two at once on one site.

## Use it

1. Right-click a folder, or some pictures, and choose **Extensions** › **Dead link checker** › **Check links**.
2. Follow it in the Queue. At the end a message says how many links were checked and how many are dead.
3. Search for `tag:"dead link"` to see the pictures.

## What counts as dead

- **Dead**: the site says the page is not found or gone, the site no longer exists, or it refuses the connection.
- **Could not check**: anything else that goes wrong, an address on this computer (`localhost`), and one on your home network that does not answer.

## What it asks for

- **File facts and sources**: to know which addresses your pictures came from.
- **Adding tags**: for `dead link`, the only tag it writes.
- **A command**: Check links, in the menu of a folder or a selection.

It contacts the sites your pictures were saved from, and no other service. Those sites see a request from your internet address, as when you open the page yourself.

## Get it

You need [Docker Desktop](https://docs.docker.com/get-docker/), running. In smidja explorer, open **Extensions** (<kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>X</kbd>), find it under **Discover** and press **Install**. The first check takes a little longer, while the app downloads the extension's image.

## More

What changed in each version is in the [changelog](CHANGELOG.md). How it works inside, its settings and building it yourself are in [DEVELOPMENT.md](DEVELOPMENT.md). It is one of the [smidja explorer extensions](../../README.md), free and open source under the [MIT licence](../../LICENSE).
