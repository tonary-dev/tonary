# Listening history

**Status:** proposed design for M3 under DEC-30. Owns what is remembered of what a person played. What discovery makes of it is in [discovery.md](discovery.md), and what counts as a listen or a skip is open (Q-12).

## What this asks of people

Nothing. A listener plays music and finds afterwards what they played, when, and how much of it. Their history is theirs: nobody else can read it, an administrator included, and they can remove any of it.

## Plays

A play is a reported interval for one occurrence on one zone. Record the source of the observation and what the reporter could establish. Acknowledging a command or prefetching bytes never creates a play. Returning to an entry begins another play.

| Recorded | Meaning |
| --- | --- |
| Who and where | The user, the playback session and the zone |
| What | The queue entry, and the track, release and asset that actually played |
| When | The time the play began and the time of its last report |
| From where to where | The position in the track at which it began and the furthest position it reached |
| How much | Reported playback time, excluding known buffering and pauses. Distinguish progress reported by a browser from samples submitted by a player. Neither proves that someone heard the music. |
| Of how much | The duration of the asset, where the probe established it |
| How it ended | Reached the end, the listener moved on, playback stopped, it failed, or unknown |

A play states what happened and judges nothing. Whether it was a listen, a skip or a sign of dislike is decided by whatever reads the history, under definitions that are still open (Q-12), so those definitions can change without the history having been recorded for the wrong one. A short play is not a dislike. The positions are recorded so that a track resumed after a reload reads as one listening in two parts and not as two skips.

The track, release and asset are recorded as the identifiers that were current when the play happened. They keep resolving after a fold, a purge or a retirement ([library.md](library.md#folding)), so a play of music that has since gone still says what it was.

Summaries can use the library's established relationships to count plays across releases by recording, or across performances by work when known. Count a play once within each summary. Correcting a relationship can change the summary without rewriting the observed play. Leave unattributed plays out of totals for specific recordings.

## Recording

The reporter assigns a play identifier scoped to its zone and execution. Merge repeated cumulative observations monotonically. Preserve the evidence boundary. A late report cannot move the session cursor or replace the active play.

A play is closed, with an unknown ending, when its zone begins another play or loses its player ([sessions.md](sessions.md#losing-the-player)). A later report for it from the same zone still completes it, since that report knows more than the server did.

Accept observations only from an authorised reporter for the identified execution, with a bound on elapsed playback time. A browser can affect only its signed-in user. A device cannot choose the history owner.

Playback control keeps the state needed to run the session and passes the listening evidence to history. History is authoritative state in PostgreSQL and is part of every backup (EP-5).

## Reading and removing

A listener can read, page and delete their own records. Reject reports for deleted plays throughout the accepted retry window. Bound that window and reject older reports before expiring deletion markers. Removing a play while the track continues must not recreate it. Invalidate affected personal recommendations.

No operation returns one user's plays to another, and the administrator role adds nothing here (PP-8). Sharing history deliberately is not part of M3.

A private browser zone attributes playback to its authenticated owner. Resolve attribution for an enrolled output under Q-12. A command from a controller alone cannot establish who heard a shared output. Leave uncertain attribution out of personal history.

Plays are kept until their owner removes them or an administrator removes the user.
