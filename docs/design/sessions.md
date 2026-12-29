# Sessions, queues and browser playback

**Status:** proposed design for M3 under DEC-17, DEC-28 and DEC-29. Owns playback control: zones, sessions, queues, what a zone is asked to do and what it reports, and how a browser plays. [playback.md](playback.md) owns the playback engine, fidelity and endpoints, which join these sessions and queues in M5. [history.md](history.md) owns what is remembered of what played, and [domain.md](domain.md) defines the terms.

A **session** in this document is a playback session. The sign-in session that authenticates a browser is [identity.md](identity.md)'s.

## What this asks of people

A listener presses play on an album or a track and hears it in the browser they are using. Nothing is set up first: the browser becomes a zone the first time it plays.

Playing something never asks what to do with the queue. A plain press replaces what was queued, the queue it replaced can be brought back, and a listener who would rather keep their queue says so once in a setting. The listener's other tabs and devices show the same queue and position and can control it. After a reload or a restart the queue and position are where they were, paused.

Four things are asked that cannot be avoided. A browser plays only the formats it can decode, so a track in another format is skipped there, visibly. A tab that has not been touched since it loaded will not start audio when told to from another device, and asks for one tap. Transitions between tracks are close to gapless and not exact; the exact case belongs to the native player. A file changed on disk since it was scanned plays after a pause of the few seconds it takes to read it again.

An operator does nothing for any of this.

## Ownership

Playback control owns zones, sessions, queues, playback intent and reported state, and the choice of which representation a zone is given for a track. It asks the library which representations a track has, and it never opens a file: media inventory serves an asset's bytes.

Listening history owns plays. Playback control passes on what a zone reports and keeps none of it.

## Zones

A zone is a stable target for playback. In M3 every zone is a browser: one installation of a browser, for one user. The server issues the zone's identifier the first time that browser plays, and the browser keeps it in its own storage, under the user it was issued to. When someone else signs in on the same browser they get a zone of their own. A zone is named after the browser and can be renamed. It belongs to its user and is visible to nobody else. Shared zones arrive with endpoints (Q-12).

When it registers, a browser states which audio formats it can decode. That is the zone's capability, and it is observed, not assumed.

A zone is **connected** while one of its tabs holds a connection to the server. One tab at a time is its **player**, the tab that produces sound, and the browser's other tabs control the same zone. A zone that is not connected keeps its identity, its name and its session.

A listener can remove a zone of theirs, which removes its session and queue and leaves their history alone. A zone that has not played for ninety days is removed in the same way, so that cleared storage and private windows do not leave zones behind for ever. The period is a setting.

## Sessions

A session owns a queue and the intent to play it. A zone has one session, created when something is first played there, and a session belongs to its zone's user. Sessions are stored in PostgreSQL and survive restarts of the server and the browser.

A session holds two things that are kept apart.

- **Intent** is what the listener asked for: the current queue entry, playing or paused, the volume, and any seek. Commands from any of the listener's clients change it.
- **Reported state** is what the player says it is doing: which entry, at what position, and whether it is playing, paused, buffering, waiting for a tap, or failed and why.

A command that is accepted has changed intent and nothing else. Clients show the reported state, and show intent as pending while the two differ, so that pressing play on a zone that then fails to start does not look like music.

### Following intent

Every command that makes what is audible jump, to another entry or another position, advances the session's **generation**. A report names its entry and the generation it is acting on. A report that carries an older generation, or names an entry that is no longer current, changes nothing in the session. A position reported from before a seek therefore cannot overwrite the position after it, and a late report from the previous track cannot overwrite the present one.

A command that is relative to what is playing, such as next and previous, names the entry the client saw as current. If that entry is no longer current, the wish has been overtaken: the command changes nothing and returns the session as it is. Pressing next as a track ends therefore never skips the track that had just begun.

A player moves to the next entry by itself when one ends, without waiting for the server, so that a slow response never puts a gap between tracks. It tells the server which entry it left and which it entered, and the server accepts that only if the entry left is still current at the same generation. If a command arrived first, the command stands and the player follows it.

### Losing the player

A dropped connection changes nothing that was asked for. The player keeps playing what it has fetched, the zone is shown as not connected, and when the player reconnects its report shows what is actually happening. A server restart looks the same to a player and is handled the same way.

Intent becomes paused, at the last reported position, when the player is known to be gone: when a freshly loaded page takes over as player, or when no player has reported for a few minutes. A page that has just loaded never starts sounding by itself, and neither does a browser that comes back after hours.

When the playing tab closes and another tab of that browser is open, the zone stays connected without a player. A tab becomes the player when the listener presses play in it, or when a command from another device asks the zone to play, subject to the tap a browser may require.

A command to play on a zone with no connected tab is refused, with a reason that says the zone is not connected.

### Moving a session

A listener can move a session to another of their zones. The queue and position go with it and it arrives paused, with a new generation. The target's own session goes to the zone the music came from, so that moving never discards a queue. This is the same change of target that will later move music from a browser to an endpoint.

## Queues

A queue is an ordered list of entries. An entry has its own identifier, names a track and optionally a preferred representation, and records where it was added from, so the same track can appear twice and each occurrence can be told apart.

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

Playback control resolves each upcoming entry for the zone it will play on: the preferred representation when the zone can decode it, and otherwise a lossless one before a lossy one among those that are present and that the zone can decode. An entry with no such representation is marked with the reason, that its files are missing or unavailable or that this browser cannot play the format, and the player passes over it.

An entry can also fail when it is fetched or decoded. The player then tries another representation of the track if there is one, and otherwise marks the entry and passes over it.

A player that cannot reach the server is in a different position from one given an entry it cannot play. It pauses and retries, and does not run through the queue marking everything failed.

## Audio for a browser

A browser fetches audio by plain HTTP from the media interface ([api.md](api.md#media-and-artwork)), naming an asset by its identifier. The request carries the sign-in cookie and is authorised like any other. Media inventory opens the asset, confirms that the file is still the one it recorded, and serves its bytes unchanged with support for byte ranges.

A file that has changed since it was recorded is not served under the old asset's name, because it may be different music. Media inventory reads that one file at once, ahead of its other work, and applies [its rules](library.md#continuity-of-assets): a retagged file is the same asset within the time it takes to read it, and the player's retry succeeds. Retagging an album therefore costs a pause of seconds on its first track and not a wait for the next scan.

M3 serves original files only. Nothing is transcoded, so the server needs no codec (DEC-25), and what a browser cannot decode it does not get. Which formats that excludes depends on the browser; ALAC outside Safari is the likely case in a real collection. Transcoding for clients that need it comes with format selection in M7.

A browser plays through its own decoder and audio stack, so Tonary knows the format it sent, the volume it asked the page to apply, and nothing after that. The signal path shown for a browser zone says so: the source format, the volume applied in the page, and then decoding, resampling and mixing marked as outside Tonary's knowledge. Browser playback makes no bit-exact claim (PP-6).

The first implementation prepares the next entry in a second audio element and switches when the current one ends. That is short of sample-exact. Whether decoding in the page can do better across the browsers that matter is a question for a spike, and the handover stays the fallback either way.

The page registers with the browser's media session, so that the keyboard's media keys, a headset and a phone's lock screen control playback and show what is playing.

## Seeing changes

Clients follow a session through a stream that carries its latest state: intent, reported state, the current entry, the queue's revision, and whether the zone is connected and has a player ([api.md](api.md#change-over-time)). The queue itself is read a page at a time, and read again when its revision changes.

A player reports its position every few seconds and at every transition. Clients advance the displayed position themselves between reports.

## Limits accepted

- A track whose only representations are in formats the browser cannot decode does not play in that browser.
- Transitions between tracks in a browser are not sample-exact.
- A browser may refuse to start audio in a tab the listener has not interacted with, and may suspend a background tab on a phone. The player reports both, and neither can be overridden from the server.
- A browser that loses its connection keeps playing only what it has already fetched.
- When a sign-in session ends, playback stops at the next fetch ([identity.md](identity.md#sessions)).
