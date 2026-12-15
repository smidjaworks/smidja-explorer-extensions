<p align="center">
  <img src="icon.svg" alt="" width="96" height="96">
</p>

<h1 align="center">Gesture drawing timer</h1>

<p align="center">
  <b>Turn your reference library into a drawing session.</b> One picture after another, against the clock.
</p>

Gesture drawing is quick practice: a pose, a short time, the next pose. This extension for smidja explorer takes the pictures from a search of your own library and shows each one for as long as you choose.

## What it does

- **Your own references**: any search of your library picks the pictures, such as `tag:figure`. Leave it empty for the newest ones.
- **Four paces**: 30 seconds, 1, 2 or 5 minutes a picture.
- **Short or long**: from 1 to 200 pictures a session.
- **Everything you drew from, at the end**: open any picture again for a longer look.

## Use it

1. Open the **Gesture drawing** tab, from the extension's page or the command palette.
2. Type a search, choose the time for each picture and how many, and press **Start**.
3. Draw. The next picture comes by itself.

## While you draw

- **Space** pauses and goes on.
- **Right arrow** skips to the next picture.
- **A click on the picture** opens it in the viewer.
- **End the session** stops early and shows the pictures so far.

The keys work while the timer has the focus: if they do not, click the empty space beside the picture.

## What it asks for

- **Searching the library**: to find the pictures for a session.
- **A preview of each picture**: to show it. The original files are not read.
- **A tab**: Gesture drawing, where the timer lives.

It contacts no service, and it changes nothing in your library.

## Get it

You need [Docker Desktop](https://docs.docker.com/get-docker/), running. In smidja explorer, open **Extensions** (<kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>X</kbd>), find it under **Discover** and press **Install**. The first session takes a little longer to open, while the app downloads the extension's image.

## More

What changed in each version is in the [changelog](CHANGELOG.md). How it works inside, its settings and building it yourself are in [DEVELOPMENT.md](DEVELOPMENT.md). It is one of the [smidja explorer extensions](../../README.md), free and open source under the [MIT licence](../../LICENSE).
