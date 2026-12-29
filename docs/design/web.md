# Web client

**Status:** proposed design for the web client from M1, under DEC-09 and DEC-24. Owns how the client is structured and what every view has in common. What the product should feel like is in [experience.md](../product/experience.md), and the operations it calls are defined by the [API](api.md).

## What this asks of people

A listener opens a URL and browses. Every view has an address that can be bookmarked, shared and reloaded, and the back button does what it does elsewhere on the web. Nothing is installed and nothing is configured in the browser.

## Structure

The client is a single-page application served by the server as static files. The server answers any path that is not an API or media path with the application, so that a reloaded or shared address opens the same view.

The client reaches the server only through the generated API client and the media URLs the API describes (PP-9). It holds no rule about the library: ordering, grouping, availability and permissions are what the server returned. Server state is fetched, cached and paged through one query layer, and components do not keep copies of it.

Dependencies beyond React are chosen in DEC-24: a router, a query layer over the generated client, and plain CSS scoped to components with shared custom properties for colour, spacing and type. No component library or utility-class framework is used, because the look of a listening product is part of the product and both are costly to remove once views depend on them.

## Views in M1

- **Albums:** releases with artwork, the first view. Ordered by album artist, then date, then title.
- **Album:** one release with its artwork, artist, date and tracks in order, each with its duration and format.
- **Artists** and **artist:** the album artists, and for one artist the releases described in [metadata.md](metadata.md#artists).
- **Library status:** each media root with its state and scan progress, and the files that failed with their errors. This is where an administrator starts a scan.

Search, editing and review are added by the deliverables that own them.

## Views in M3

- **Player:** always present once something has been played. It shows what is playing with its artwork, the position, and controls for play, pause, previous, next, seek and volume. It shows the reported state, and a command that has not yet taken effect as pending ([sessions.md](sessions.md#sessions)).
- **Queue:** the entries that played, the current one and those to come, with removal, reordering and clearing, and bringing back the queue that the last play replaced. An entry that cannot play here is marked with the reason.
- **Play actions:** every album and track offers play, play next and add to queue, and the first is what a plain press does. Whether play replaces the queue or inserts into it is the listener's setting, and replacing is the default ([sessions.md](sessions.md#queues)).
- **Zones:** where the listener has more than one zone, which one this client controls, and moving a session between them.
- **History:** the listener's own plays, newest first, with how much of each was heard, and removal.

The tab that plays keeps playing while the listener moves between views. Only one tab of a browser plays, and the others show and control the same session.

## What every view does

- **Tells loading, failure and empty apart.** A list that is loading, a request that failed and a library with nothing in it look different, and a failure says what could not be loaded and offers to try again. An empty library says whether a scan is running or a root is unavailable.
- **Shows what is there, marked.** A track that is unavailable, missing or awaiting verification is listed in place and marked in the words of [library.md](library.md#states), and does not make its neighbours unusable.
- **Stays quick on a large library.** Lists load a page at a time as the listener scrolls, and artwork loads when it is about to be seen, at the rendition its size needs. The measure is a library of a hundred thousand tracks.
- **Works on a phone and a desktop.** One layout adapts to both; no view requires hover or a wide screen.
- **Is usable without a pointer.** Every action is reachable from the keyboard and is a real link or button, and artwork carries a text alternative.
- **Keeps upkeep out of the way.** Scan progress and problems with roots appear as one quiet indicator that leads to library status, and never as a dialog over what the listener is doing.

## Tests

Views are tested as components against a stubbed transport, through what a person sees and does: the text and roles on screen for a given set of responses, loading and failure included. Tests do not assert on component internals or on the generated client.
