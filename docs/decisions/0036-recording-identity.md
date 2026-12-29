# 0036 — Link recordings across releases and save release tracks in playlists

**Status:** proposed decision record. The [register](README.md) governs its use.

- **Decision:** DEC-36
- **Answers:** what a saved track identifies under REQ-03 and PP-3

## Question

How can Tonary recognise music a listener has heard elsewhere while preserving the particular release track they chose?

## Context

A listener saves a track from an album. They later acquire a remaster and prefer it for ordinary album playback. A compilation also contains the original recording. Discovery benefits from knowing about all three appearances. The playlist still means the track the listener saved.

## Alternatives

- Saving a path breaks the reference on a move and can play unrelated music after a replacement. Saving an asset also ties the choice to one encoding.
- Saving a recording and resolving it at play time lets a new import or corrected match change the playlist. It also requires identifying the recording before saving the track.
- Scoping recordings to a release group loses the connection between an album and a compilation. Sharing a track across those releases loses their distinct positions and credits.

## Decision

Give a recording an independent identity across the library. The library owns the [association with a release track](../design/metadata.md#recording-links). A listener can use that track while its recording is unknown.

Curation saves the [ordered release tracks](../design/domain.md#playlist-and-queue-semantics) the listener chose. Changing the recording link, grouping or preferred version cannot change those choices. A different release track requires an explicit playlist edit.

## Evidence

The [synthetic library](../../internal/musicfixture/manifest.go) gives two counterexamples to using audio equality as musical identity. *Still Current* has identical samples at different positions on an album and a compilation. *Low Water* has different samples on two masters of one recording. These are authored fixture facts. They say nothing about the accuracy of an automatic matcher.

## Consequences

The library can correct a recording link without migrating playlists, queues or plays. A listener may have to choose a replacement for an unavailable entry even when another release contains the recording. Tonary can offer those appearances as alternatives. DEC-20 still governs continuity of the same track. DEC-34 governs a fresh album selection.

## Revisit when

Revisit how a track refers to recordings when a continuous mix, medley or recording split across tracks needs more detail than a whole-track link allows.
