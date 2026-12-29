# Listening history

**Status:** proposed design for M3 under DEC-30. Owns what is remembered of what a person played. What discovery makes of it is in [discovery.md](discovery.md), and what counts as a listen or a skip is open (Q-12).

## What this asks of people

Nothing. A listener plays music and finds afterwards what they played, when, and how much of it. Their history is theirs: nobody else can read it, an administrator included, and they can remove any of it.

## Plays

History is a record of **plays**. A play is one stretch of a zone playing one queue entry, from when it starts to sound until it ends or the player leaves it. Playing a track twice is two plays, and so is returning to an entry after playing another, or resuming one after the page was reloaded. A zone has at most one play open.

| Recorded | Meaning |
| --- | --- |
| Who and where | The user, the playback session and the zone |
| What | The queue entry, and the track, release and asset that actually played |
| When | The time the play began and the time of its last report |
| From where to where | The position in the track at which it began and the furthest position it reached |
| How much | The audible time: how long sound was produced, leaving out pauses and buffering. Replaying a passage counts again, so it can exceed the length of the track |
| Of how much | The duration of the asset, where the probe established it |
| How it ended | Reached the end, the listener moved on, playback stopped, it failed, or unknown |

A play states what happened and judges nothing. Whether it was a listen, a skip or a sign of dislike is decided by whatever reads the history, under definitions that are still open (Q-12), so those definitions can change without the history having been recorded for the wrong one. A short play is not a dislike. The positions are recorded so that a track resumed after a reload reads as one listening in two parts and not as two skips.

The track, release and asset are recorded as the identifiers that were current when the play happened. They keep resolving after a fold, a purge or a retirement ([library.md](library.md#folding)), so a play of music that has since gone still says what it was.

## Recording

A player gives each play an identifier of its own when it starts, and reports the play repeatedly with its figures so far: every few seconds, at each transition, and when the page is closed. The server keeps one record per identifier and takes the greatest audible time and furthest position reported, so a report that is repeated, delayed or out of order changes nothing.

A play is closed, with an unknown ending, when its zone begins another play or loses its player ([sessions.md](sessions.md#losing-the-player)). A later report for it from the same zone still completes it, since that report knows more than the server did.

A browser is an untrusted reporter, and the only history it can affect is its own user's. The server accepts a report only from the zone the play belongs to, signed in as that zone's user, and bounds the audible time by the time that has passed since the play began.

Playback control passes reports on and keeps nothing of them. History is authoritative state in PostgreSQL and is part of every backup (EP-5).

## Reading and removing

A listener reads their own plays, newest first, a page at a time, and can remove one play, the plays of a period, or all of them. Removal deletes what the record said and is not hidden state that could be restored. The identifier alone is remembered for a day, so that a report still on its way, or a play removed while it is sounding, cannot bring the record back.

No operation returns one user's plays to another, and the administrator role adds nothing here (PP-8). Sharing history deliberately is not part of M3.

A play is attributed to the user who owns the playback session. Browser zones are private, so that is always the person listening; attribution in a shared zone is decided with endpoints (Q-12).

Plays are kept until their owner removes them or an administrator removes the user.
