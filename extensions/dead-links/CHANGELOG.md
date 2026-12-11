# Changelog

Each version's notes are under a heading naming it; smidja explorer shows them on the extension's page and in Updates' What changes.

## 0.1.0

The first version (milestone M1).

- Check links, on a folder or on picked files: every address of the pictures' sources is asked whether it is still there, four at a time and two at most on one host.
- A picture whose page is gone (404, 410, a site that does not resolve, a refused connection) is tagged `dead link`; a server error or a timeout is never counted as dead.
- A toast at the end of a run with the counts of the whole run.
