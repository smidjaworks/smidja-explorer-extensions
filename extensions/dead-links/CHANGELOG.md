# Changelog

Each version's notes are under a heading naming it; smidja explorer shows them on the extension's page and in Updates' What changes.

## 0.1.1

- A picture saved from this computer (`localhost`, such as a local image generator) is no longer tagged `dead link`: the checker runs in a container and cannot reach it, so it counts as could not check. The same goes for an address of your home network that does not answer.
- A site that says "not found" to the checker's first, short request is asked again in full before the page counts as gone.
- The toast counts each address once: a dead post shared by five pictures is one dead link on five pictures.
- Pictures tagged by mistake with 0.1.0 keep the tag: remove it by hand.

## 0.1.0

The first version (milestone M1).

- Check links, on a folder or on picked files: every address of the pictures' sources is asked whether it is still there, four at a time and two at most on one host.
- A picture whose page is gone (404, 410, a site that does not resolve, a refused connection) is tagged `dead link`; a server error or a timeout is never counted as dead.
- A toast at the end of a run with the counts of the whole run.
