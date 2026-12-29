# Web client

**Status:** proposed design for the web client from M1, under DEC-09 and DEC-24. Owns how the client is structured and what every view has in common. What the product should feel like is in [experience.md](../product/experience.md), and the operations it calls are defined by the [API](api.md).

## What this asks of people

A listener opens a URL and browses. Every view has an address that can be bookmarked, shared and reloaded, and the back button does what it does elsewhere on the web. Nothing is installed and nothing is configured in the browser.

## Structure

The client is a single-page application served by the server as static files. The server answers any path that is not an API or media path with the application, so that a reloaded or shared address opens the same view.

The client reaches the server only through the generated API client and the media URLs the API describes (PP-9). It holds no rule about the library: ordering, grouping, availability and permissions are what the server returned. Server state is fetched, cached and paged through one query layer, and components do not keep copies of it.

Dependencies beyond React are chosen in DEC-24: a router, a query layer over the generated client, and plain CSS scoped to components with shared custom properties for colour, spacing and type. No component library or utility-class framework is used, because the look of a listening product is part of the product and both are costly to remove once views depend on them.

## Album experience

The album page offers one-action **Play** and an inline **Versions** selector when alternatives exist (DEC-35). The [library](metadata.md#album-views) supplies the choices. Selecting another track list updates the tracks in place. Selecting a different source for the same list keeps the musical order. Omit choices that have only one option.

Use the available metadata for version labels. Let listeners choose which fields appear and where within the view. Leave unknown details unspecified. The track list itself shows what will play, without invented edition names or a separate comparison view.

Keep inspection, playing once and saving a preference separate. Inspecting a version starts nothing and saves nothing. Show the usual choice independently of the version being inspected and the one already queued. A listener can undo a saved choice.

## Views in M1

- **Albums and search** — Find an album by title, credit or artist, inspect its versions and remember a choice. A listener can correct a grouping without editing a file.
- **Edition:** artwork, credits, date and ordered tracks with duration, format and availability. Mark missing tracks before playback.
- **Artists** and **artist:** the album artists, and for one artist the releases described in [metadata.md](metadata.md#artists).
- **Library status:** each media root with its state and scan progress, and the files that failed with their errors. This is where an administrator starts a scan.

Keep a bookmarked edition reachable after a change to album membership. Show the other versions without requiring a management workflow.

## Views in M3

- **Player:** show the controlled room, observed playback and pending commands separately. Offer play, pause, seek, previous, next and safe volume control where supported.
- **Queue:** the entries that played, the current one and those to come, with removal, reordering and clearing, and bringing back the queue that the last play replaced. An entry that cannot play here is marked with the reason.
- **Play actions:** every album and track offers play, play next and add to queue, and the first is what a plain press does. Whether play replaces the queue or inserts into it is the listener's setting, and replacing is the default ([sessions.md](sessions.md#queues)).
- **Zone:** select an authorised output and inspect its signal path and recovery options. Opening the controller never registers a browser audio device.
- **History:** the listener's own plays, newest first, with how much of each was heard, and removal.

Closing a controller leaves the remote player running. When browser rendering is added, just one tab produces sound for its browser zone.

## What every view does

- **Tells loading, failure and empty apart.** A list that is loading, a request that failed and a library with nothing in it look different, and a failure says what could not be loaded and offers to try again. An empty library says whether a scan is running or a root is unavailable.
- **Shows what is there, marked.** A track that is unavailable, missing or awaiting verification is listed in place and marked in the words of [library.md](library.md#states), and does not make its neighbours unusable.
- **Stays quick on a large library.** Lists load a page at a time as the listener scrolls, and artwork loads when it is about to be seen, at the rendition its size needs. The measure is a library of a hundred thousand tracks.
- **Works on a phone and a desktop.** One layout adapts to both; no view requires hover or a wide screen.
- **Is usable without a pointer.** Every action is reachable from the keyboard and is a real link or button, and artwork carries a text alternative.
- **Keeps upkeep out of the way.** Scan progress and problems with roots appear as one quiet indicator that leads to library status, and never as a dialog over what the listener is doing.

## Tests

Exercise the joined album workflow through the built client and the production API as described in [the feature workflow](../../CONTRIBUTING.md#deliver-a-feature). Test display variants as components against a stubbed transport, through what a person sees and does: the text and roles on screen for a given set of responses, loading and failure included. Tests do not assert on component internals or on the generated client.
