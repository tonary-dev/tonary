# Sessions, queues and browser playback

**Status** — Proposed session and queue design under DEC-32. Browser rendering is a later application of this contract (DEC-28 and DEC-29). [Playback](playback.md) owns execution. [History](history.md) owns the observations kept for each listener.

A **session** in this document is a playback session. The sign-in session that authenticates a browser is [identity.md](identity.md)'s.

## What this asks of people

A listener picks a version and a room on a web controller. Another authorised controller can see or change that session. Closing either page has no effect on native playback. A restart restores the queue paused. The operator enrols the player once.

A later browser player registers on first use. It may need a local tap, may skip formats it cannot decode and cannot promise sample-exact transitions.

## Ownership

Playback control owns zones, sessions, queues, playback intent and reported state, and the choice of which representation a zone is given for a track. It asks the library which representations a track has, and it never opens a file: media inventory serves an asset's bytes.

Listening history owns plays. Playback control holds the latest observed state and passes the evidence of a play to history.

## Zones

A zone is a stable target. An enrolled player can expose an output to playback control. Keep the user issuing a command, the authority to use the zone and the person credited for listening distinct. Resolve Q-12 for the trial before enabling room history. A trial with one authorised owner need not decide every future group rule.

### Browser zones when the browser renders audio

A private browser zone is scoped to the installation and signed-in user. Store its server-issued identifier under that user. Changing accounts exposes neither the previous user's zone nor its queue.

When it registers, a browser states which audio formats it can decode. That is the zone's capability, and it is observed, not assumed.

A zone is **connected** while one of its tabs holds a connection to the server. One tab at a time is its **player**, the tab that produces sound, and the browser's other tabs control the same zone. A zone that is not connected keeps its identity, its name and its session.

A listener can remove a zone of theirs, which removes its session and queue and leaves their history alone. A zone that has not played for ninety days is removed in the same way, so that cleared storage and private windows do not leave zones behind for ever. The period is a setting.

## Sessions

A zone has one active session. Its durable queue and intent survive a restart. A controller holds no exclusive ownership just because it opened the session. Device authority to execute the current plan ends when the player is replaced or its grant is revoked.

A session holds two things that are kept apart.

- **Intent** is what the listener asked for: the current queue entry, playing or paused, the volume, and any seek. Commands from any of the listener's clients change it.
- **Reported state** is what the player says it is doing: which entry, at what position, and whether it is playing, paused, buffering, waiting for a tap, or failed and why.

A command that is accepted has changed intent and nothing else. Clients show the reported state, and show intent as pending while the two differ, so that pressing play on a zone that then fails to start does not look like music.

### Following intent

Every command that makes what is audible jump, to another entry or another position, advances the session's **generation**. A report names its entry and the generation it is acting on. A report that carries an older generation, or names an entry that is no longer current, changes nothing in the session. A position reported from before a seek therefore cannot overwrite the position after it, and a late report from the previous track cannot overwrite the present one.

A command that is relative to what is playing, such as next and previous, names the entry the client saw as current. If that entry is no longer current, the wish has been overtaken: the command changes nothing and returns the session as it is. Pressing next as a track ends therefore never skips the track that had just begun.

A player may prepare only a transition authorised by playback control. A report identifies the execution, generation, predecessor and approved successor. Check all four before advancing the session. A queue revision alone would invalidate unrelated tail edits. A predecessor alone would allow a removed successor to become current.

Q-17 must specify when withdrawal stops being possible. Exercise A playing with B prepared and C next. Remove B before commitment and observe A followed by C. If B is already irrevocably committed, surface that fact and define the resulting skip. Preserve what sounded in history even when the report is late. Test the same timeline with a dropped connection and a duplicate report.

### Losing the player

A lost controller changes no playback intent. On loss of the player connection, mark observed state uncertain. The renderer may finish only authorised buffered work. Reconcile actual output before issuing a fresh plan. After a server restart require explicit resume and a safe volume. Fence old player instances on reassignment.

### Additional behaviour for a browser player

Intent becomes paused, at the last reported position, when the player is known to be gone: when a freshly loaded page takes over as player, or when no player has reported for a few minutes. A page that has just loaded never starts sounding by itself, and neither does a browser that comes back after hours.

When the playing tab closes and another tab of that browser is open, the zone stays connected without a player. A tab becomes the player when the listener presses play in it, or when a command from another device asks the zone to play, subject to the tap a browser may require.

A command to play on a zone with no connected tab is refused, with a reason that says the zone is not connected.

### Moving a session

Session transfer is a later operation. Recheck authority for both zones, preserve both queues, re-evaluate the output policy and require safe resume. Moving a session cannot carry a headphone correction to a different output by accident.

## Queues

An entry is one occurrence of a track in a selected edition, with an optional representation hint, any explicit transfer constraint and an origin. Resolve the album view once when queueing. Keep the chosen release, its order and repetitions when new editions arrive or the view changes.

For a [static playlist](domain.md#playlist-and-queue-semantics), copy the saved occurrences and constraints directly into the queue. Bypass album preference ranking. A recording link cannot supply a substitute for an unavailable entry, including on retry or resume.

| Action | Effect |
| --- | --- |
| Play | Replace the queue with what was pressed and start the entry that was pressed, or the first. Under the listener's setting, insert after the current entry and start instead |
| Play next | Insert after the current entry |
| Add to queue | Append |
| Remove, move | Named by entry; a move says which entry to go before or after |
| Clear | Remove everything after the current entry |

Playing an album from its third track queues the whole album and starts at the third. Removing the current entry moves playback to the one after it.

A plain press on an album or a track replaces the queue by default. A listener can change that to inserting, which keeps what was queued; the setting is stored with their user, so it holds in every browser they use. Play next and add to queue are always offered beside it, so keeping a queue never depends on the setting.

Replacing is the one action that can discard a queue the listener built, and asking first would put a question on the commonest action in the product. The replaced queue is kept instead, with its position, until the next replacement, and one action brings it back.

Entries that have played stay behind the current one, so the listener can go back, up to a fixed number; older ones leave the queue by themselves. What played is remembered by listening history, not by the queue. The entries still to come have a maximum, and an addition that would exceed it is refused with that reason. Neither bound is reached by ordinary listening.

Edits name entries and never positions, so edits from two clients at once both apply. An edit that names an entry which has gone is refused and changes nothing. Each edit advances the queue's revision.

At the end of the queue playback stops. Shuffle and repeat are not part of M3.

### Entries that cannot play

Playback control resolves an occurrence against present representations of that track, the output and the policy. Preserve the selected edition. Prefer a compatible explicit representation, otherwise lossless before lossy when permitted. Mark an unavailable entry with a reason. An explicit transfer constraint excludes other transfers. A strict incompatibility cannot select a processed plan.

An entry can also fail when it is fetched or decoded. The player reports the failure. Playback control may authorise a different representation within the same version and policy constraints. Otherwise it marks the entry and allows the next authorised transition.

A player that cannot reach the server is in a different position from one given an entry it cannot play. It pauses and retries, and does not run through the queue marking everything failed.

## Audio for a browser

A browser fetches audio by plain HTTP from the media interface ([api.md](api.md#media-and-artwork)), naming an asset by its identifier. The request carries the sign-in cookie and is authorised like any other. Media inventory opens the asset, confirms that the file is still the one it recorded, and serves its bytes unchanged with support for byte ranges.

A file that has changed since it was recorded is not served under the old asset's name, because it may be different music. Media inventory reads that one file at once, ahead of its other work, and applies [its rules](library.md#continuity-of-assets): a retagged file is the same asset within the time it takes to read it, and the player's retry succeeds. Measure the resulting pause under slow storage and bound the retry.

Browser rendering initially serves original files. Measure unsupported formats before selecting a transcoding path.

A browser plays through its own decoder and audio stack, so Tonary knows the format it sent, the volume it asked the page to apply, and nothing after that. The signal path shown for a browser zone says so: the source format, the volume applied in the page, and then decoding, resampling and mixing marked as outside Tonary's knowledge. Browser playback makes no bit-exact claim (PP-6).

The first implementation prepares the next entry in a second audio element and switches when the current one ends. That is short of sample-exact. Whether decoding in the page can do better across the browsers that matter is a question for a spike, and the handover stays the fallback either way.

The page registers with the browser's media session, so that the keyboard's media keys, a headset and a phone's lock screen control playback and show what is playing.

## Seeing changes

Clients follow a session through a stream that carries its latest state: intent, reported state, the current entry, the queue's revision, and whether the zone is connected and has a player ([api.md](api.md#change-over-time)). The queue itself is read a page at a time, and read again when its revision changes.

A player reports its position every few seconds and at every transition. Clients advance the displayed position themselves between reports.

## Limits of browser rendering

- A track whose only representations are in formats the browser cannot decode does not play in that browser.
- Transitions between tracks in a browser are not sample-exact.
- A browser may refuse to start audio in a tab the listener has not interacted with, and may suspend a background tab on a phone. The player reports both, and neither can be overridden from the server.
- A browser that loses its connection keeps playing only what it has already fetched.
- When a sign-in session ends, playback stops at the next fetch ([identity.md](identity.md#sessions)).
