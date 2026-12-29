# Library inventory and identity

**Status:** proposed design under [DEC-20](../decisions/0020-media-identity.md). Owns media roots, scans and their evidence, and what keeps an asset and a track the same through changes on disk. [metadata.md](metadata.md) owns what the tags of those files become for browsing, and [domain.md](domain.md) defines the terms.

## What this asks of people

The operator lists the directories that hold music, and that is all the setup there is. Nothing is placed on the storage, scans start by themselves, and a restart, a remount or a reorganised folder needs no action. Moving a root to a different path is the one step that stays with the operator, because the alternative is to guess that a tree at an unfamiliar path is a collection already known.

A listener can browse a file as soon as its probe succeeds. Until its digest arrives, a moved file may appear as a new entry. Unambiguous evidence restores continuity. Ambiguous matches stay playable without silently transferring corrections or history.

An administrator can review uncertain matches by album and can undo automatic changes in the same view. Leave a case open without interrupting listening. Retirement requires a deliberate decision.

## Ownership

Media inventory owns roots, locations, assets, their observations and states, scans, and the decision that a file is a particular asset. It is the only code that reads a media root.

The library owns tracks, the association of assets with tracks, releases, [recording links](metadata.md#recording-links), joins, musical identity folds and review. It never reads the filesystem.

Inventory tells the library what changed through one contract that inventory defines: assets published, an observation replaced, an asset gone missing, and a present asset identified as a missing one. The library applies each inside the transaction that records the change, so that a playable asset is never visible without its track and a fold is never half applied. Neither writes the other's tables.

## Media roots

A media root is one independently mounted, read-only tree, configured by its absolute path ([architecture.md](architecture.md#configuration-operations-and-deployment)). The first time a path is configured, the root gets a random UUID in PostgreSQL, and that identifier is bound to the path from then on. The identifier appears in scan status. To move a root, the operator configures the new path together with that identifier; a new path given alone is a new root. Removing a path from configuration makes its root unavailable and keeps its inventory.

Configuration is rejected when two roots share a path or one lies inside another. Reads are confined to the opened root directory: a scan follows no symlink and crosses into no nested mount, and it reports each one it skipped.

### Recognising a root

A path that opens is not evidence that the collection is there, because an unmounted share leaves an empty directory and a wrong mount leaves someone else's files. A root is therefore recognised from what Tonary already recorded on it, and until it is recognised nothing on it is read as a change.

- A root with no recorded files is trusted as soon as its directory opens. An empty listing then means that no music was found and establishes nothing else. This is the case in which a wrong first mount imports unrelated music.
- For a known root, look for a recorded path or an equal whole-file digest. A wholesale replacement with no such evidence remains unavailable. A match establishes a candidate root, never authority to change a track identity.
- A root without a witness is **unavailable**, an empty listing included. Its inventory stays as it was, access to its files is withheld, status gives the reason, and the next scan tries again.

Bound digest searches to files of a recorded size. Keep progress between scans and stop when a witness is found. A re-encode that changes all paths and lengths cannot be recognised by this check.

Recheck the opened root against its configured path before each batch commit. Discard the affected uncommitted batch on substitution. Retain earlier committed observations as unavailable and establish no new absence for that root until a complete recognised scan. An incomplete scan never supplies evidence for deletion.

Requiring a majority of recorded files instead of one witness was rejected because it would report an ordinary large clear-out as an outage. Accepting one witness lets a different tree that shares a single path or file pass. Its music appears and the recorded files go missing. Restoring the mount and scanning again brings the recorded files back and makes the foreign ones missing, and music that is missing in its entirety is not listed. A root whose last file was removed, or whose every file was replaced by different files in new folders, looks like an outage, and is settled by removing the root, retiring it and configuring the path again.

## Scans

Media inventory runs one scan at a time across all configured roots (DEC-10). A scan starts when the server starts, then at a configured interval that defaults to one hour, and when an administrator asks for one. The interval is a proposal to revisit once a walk of the real collection has been measured (Q-14).

A **quick scan** enumerates every root and reads only files that are new or whose hints changed. A **full verification**, requested by an administrator who suspects a missed change, reads every file again and treats a difference as a changed file. It cannot make a remote filesystem refresh its cache. A request for a quick scan while a scan is running returns the running one; a request for a full verification is refused until the running scan ends.

Outside any scan, media inventory reads a single file at once when that file is asked for and its hints no longer match what was recorded ([sessions.md](sessions.md#audio-for-a-browser)), and applies the same rules to it as a scan would.

### Evidence

| Evidence | Use | Cost over NFS |
| --- | --- | --- |
| Byte length, modification time and change time | Hints: unchanged hints at an unchanged location let a quick scan keep the recorded observation | One metadata lookup per file |
| Device and inode | Detecting substitution while one file is being read, and diagnostics. A difference between scans means nothing, because both change across remounts | None beyond the lookup |
| Probe: codec, sample rate, bit depth, channels, sample count, embedded tags and pictures, with parser version and errors | Browsing, and the technical comparison below | A read of headers and metadata blocks |
| Whole-file digest: SHA-256 of every byte, with length | Recognising the same file at another location | One sequential read of the file |
| Audio digest: SHA-256 of the encoded audio with its stream parameters, excluding tags, pictures and padding | Recognising the same audio after a retag | Computed during the same read |

The audio digest of a FLAC file covers every byte after the last metadata block, and is compared together with the codec, sample rate, channel count, bit depth and total samples from its stream header. A checksum stored in the file is never trusted in its place. Other formats get the same evidence as they are ingested: complete frames outside tag blocks for MP3 and ADTS AAC, the audio samples named by the sample tables for MP4, and reassembled packets without the comment packet for Ogg. Where the boundaries of the audio cannot be established, the audio digest is unknown, and unknown never equals anything.

Decoded samples were rejected as the basis for the audio digest because decoding costs far more than hashing and the result still recurs across unrelated releases. Technical properties alone were rejected for asset identity because a different master of the same length has the same properties; they are used below only where the location already points at one track, and as a reason to ask.

Reading happens inside the server process, without an external program (DEC-25), so that the bounds and checks here cover everything that touches a file. Every read is bounded in concurrency and memory, checks for cancellation between reads and yields to playback. Probing and hashing use one opened file, and afterwards confirm that the hints are unchanged and that the path still names the file that was read. A probe reads headers and does not establish that the audio is intact; a file found damaged when it is read in full is marked with that error.

Image files named `cover`, `folder` or `front` beside audio are recorded with their hints and digest as sources of artwork ([metadata.md](metadata.md#artwork)). They are not assets and are never witnesses. A scan reads no other kind of file.

### Coverage

A scan continues past a directory it cannot list and records the uncovered prefix with the reason. Recorded files under that prefix become unavailable, and nothing is taken to be gone from under it. The rest of the root is handled normally. A cancelled or interrupted scan is treated the same way for whatever it did not reach. A prefix with no recorded files under it is reported and has no other effect.

### States

An asset is in one of these states, and they are the words the API and the interface use.

| State | Meaning |
| --- | --- |
| Present | Its file was at its location in the last scan that covered it. A present asset whose digests are not yet known is also **awaiting verification** |
| Unreadable | Its file is there and the last attempt to read it failed or was overtaken by a change. Its recorded observation stands, and the next scan reads it again |
| Unavailable | Its root is unavailable or its directory could not be listed. Nothing is known about the file now |
| Missing | A complete enumeration of its recognised root, covering its location, did not find it, or found other content there |

A track is **playable** when a representation is present, **missing** when all its representations are missing, and **unavailable** otherwise. A release whose tracks are all missing is not listed for browsing; it is still reached by anything that refers to it, and by an administrator. Unavailable music stays listed and marked, so that an outage is never mistaken for an emptied library.

### Publishing what a scan finds

A file at a location with no recorded asset is probed and committed at once, in small batches and a directory at a time, with a new asset identifier, its track and its place in a release. It is browsable from that moment and awaiting verification. This holds for a first import, a resumed one, a new album and a root added later.

A file whose hints changed is read in full before anything about it is concluded, and until then its asset keeps its recorded observation. The changed files of one scan are read first and interpreted together.

An asset is marked missing when the enumeration of its root is complete.

Reading the remaining files in full follows in the background and fills in their digests. Files that could settle something are read first: changed files, then new files while any asset is missing. A digest attaches only to the observation it was computed from; if the file changed meanwhile, the result is discarded and the next scan sees a changed file. Completed reads survive a restart.

Publishing before the bytes are known means that a moved file is first shown as new music, while what referred to it shows as missing. When its digests arrive, the two are recognised as one under the rules below and [folded](#folding). Holding new files back until they were hashed was rejected: it would never give a moved file a second identity, and it would keep a first import, a second root and every new album hidden for as long as their bytes take to read.

Scan status reports, for each root, whether it is recognised and why not, its uncovered prefixes, and counts of files found, awaiting verification, unreadable and missing, with the error for each file that failed (REQ-10).

## Continuity of assets

An asset is one file occurrence with its own opaque identifier; a copy, even a hard link, is another asset. Whether a file is a recorded asset is decided on evidence about bytes or audio and never on a name.

At a recorded location:

1. **Same bytes.** Unchanged hints, or an equal whole-file digest after a reread. Nothing changes.
2. **Same audio.** Changed bytes with an equal audio digest: a retag. The asset keeps its identifier, and its observation is replaced.

Otherwise the file there is a new asset, and the recorded one is missing.

Between a missing asset and a present one that was first seen after the missing one was last seen:

3. **Same bytes.** They share a whole-file digest: a move, within a root or across roots.
4. **Same audio.** They share an audio digest, and the present file's bytes equal those of no other recorded asset: a move and a retag together, as a tagger that renames files produces. The condition keeps a copy of a file that is still in place from being taken for a different file that left.

In both cases the present asset is the missing one, and the missing one is folded into it. The comparison is made whenever either side changes: when a present asset's digests arrive and when an asset goes missing. It therefore does not matter in which order scans saw the two, or that a root was unavailable in between. An asset that was present alongside the missing one is a copy and claims nothing. When more than one missing asset or more than one later arrival shares the evidence, nothing is folded automatically, unless the missing assets represent the same track, in which case any pairing gives the same result.

An asset that is unavailable or unreadable is not missing and is never taken to have moved. An asset whose digests were not yet known when its file changed or vanished cannot be recognised under rules 2 to 4; its track can still continue under the rules that follow.

A file copied and then removed from its old place is indistinguishable from a move, and is treated as one.

## Continuity of tracks

Playlists, queues, corrections and listening facts refer to tracks, so a track is what has to survive. A track has one or more **representations**: the assets that can play it. An asset represents one track.

A location narrows the candidates. A new asset can join a track only when the evidence singles out the same release track and no stronger evidence contradicts the association. A shared recording alone cannot establish this. Otherwise start a track of its own in a release chosen by [metadata.md](metadata.md#releases).

- **At the same location.** Join when unambiguous track tags agree and no stronger evidence contradicts them. Equal technical properties alone may suggest a [review](#review). Contradictory title or artist evidence must never silently redirect a playlist.
- **In the same directory.** Look for a track that has, or last had, a representation in that directory with equal track tags. A FLAC can join an MP3 of the same release track in either scan order. Evidence of a different release rules out the join even if the tags used for comparison agree.

The **technical properties** are codec, sample rate, bit depth, channels and sample count, and they are equal only when the probe established each of them exactly. The **track tags** are album, disc number, track number, title and artist. Album and title must be present with one value each, numbers are compared as numbers with absent equal to absent, and text is compared exactly after Unicode normalisation and trimming. If more than one track qualifies, the file joins none.

Record why a representation joined, expose the evidence and provide a visible way to separate it. A separated pair cannot rejoin automatically. Until that path exists, leave uncertain cases distinct.

An unambiguous match under the asset continuity rules identifies a moved file. When it contradicts a provisional join, reconsider that association before making any musical decision. An asset that moves while another representation remains must not take the old track, its release, corrections or history into an unrelated release. Reattach the moved representation where evidence is unambiguous. Otherwise preserve the existing track and present the conflict for review.

A track's identifier never derives from its path, tags, position or recording link. Correcting them leaves it unchanged. Inventory never rewrites [saved selections](domain.md#playlist-and-queue-semantics) or [listening facts](history.md#plays). Until playback defines how a representation is chosen (M3), a track displays the properties of its lossless representation where it has one, and otherwise of the one recorded first.

A track that is unavailable or missing stays where a playlist or album lists it, marked, and does not stop the rest from playing.

## Folding

Inventory owns aliases for file occurrences. The library independently decides whether a provisional track and an older track refer to the same release position. Moving an asset or grouping editions never suffices on its own. Both automatic and administrator-confirmed folds must preserve release track identity. A fold cannot redirect references to a different appearance of the recording (DEC-36). A track with another present representation cannot be automatically folded away.

An old asset identifier resolves to the present asset. Fold a missing track only when its representations have gone and the evidence establishes one successor in the same release context. Fold an empty release automatically only when all its tracks continue into a single compatible release. Keep ambiguous splits explicit. Each owner resolves its own aliases, checks for cycles and records the evidence in the same transaction.

Retain both sides of every correction and lock. Conflicting explicit decisions require review before an automatic fold. Keep references to the original identities so that withdrawal can restore them without rewriting history. Test a later edit to the survivor followed by withdrawal.

Every fold records its evidence and whether a rule or a person made it. An administrator can withdraw one, which restores what was folded as it was; a withdrawn pair is not folded again automatically.

Keeping the older identifier as the survivor was rejected because the present track is the one whose files, release and position are right now, and it may be an established track with a life of its own.

## Review

A review candidate pairs a missing track with a present asset of another track when the two share a whole-file digest, an audio digest, or the album, disc number, track number and title. Exactly equal technical properties also count, for a present asset first seen after the missing one was last seen; among files that coexisted they are too common to mean anything. A file that replaced a representation at its location without joining its track is a candidate for that track whatever it shares. Candidates are raised when either side changes, so the order of scans does not decide whether one appears. A track that is only unavailable raises none.

Candidates are grouped by the release of the missing tracks, and show the locations, states and evidence on both sides, in agreement and in conflict. An administrator confirms or rejects a group in one action, with exceptions for single tracks. Confirmation applies the [folding rules](#folding) to each selected pair. Exclude other release appearances from a group confirmation even when their audio matches. A rejection is remembered while its evidence is unchanged. A candidate lapses when its track is playable again or the present asset has gone.

Every decision records its actor, reason and the versions of the evidence it was made on, is refused if that evidence has since changed, and requires the administrator role on the server (PP-8, PP-9). Nobody has to answer: an unanswered candidate leaves the old track missing and the new one playable.

## Ending eligibility

A missing asset stays eligible to return indefinitely, at its old location or another. Two administrator actions end that, and neither touches a source file.

- **Purge** missing assets, one or a release's worth at a time. An asset that is unavailable, unreadable or present again is refused.
- **Retire** a root that the operator removed from configuration, whether or not its storage still exists. The request names the root's identifier and its inventory revision. Every asset whose latest location is on that root is retired, and assets that already moved elsewhere are kept. A retired identifier is never reused, and removing a root or losing its mount never retires anything by itself.

Purged and retired assets leave matching, review and playable inventory, and their rebuildable derivations are discarded. Their identifiers, last evidence, track associations and the decision stay as tombstones. Tracks left without an asset are not listed; they, their corrections, playlist entries, preferences and private history are kept, and a playlist entry for one shows what it was. A file found again later is a new asset.

Neither action is needed for the library to look right, since music that is missing in its entirety is already not listed. Review decisions, purge and retirement are serialised with scans and with changes to configuration, and each rechecks its conditions in its transaction.

## Accepted limits

- A file replaced by one with identical length and timestamps escapes a quick scan, as does a change hidden by a filesystem cache. Full verification reads the bytes again.
- Between the probe of a moved file and the arrival of its digests, the music is new and what referred to it is missing. Anything a person does to the new entry in that time is kept by the fold.
- A file that is moved, retagged and re-encoded in one step shares no digest with what it was. It appears as new music, and a review is raised only where tags or exact technical properties still agree.
- Re-encoding changes the audio digest. A re-encoded file keeps its track through the location and directory rules and is a new asset.
- An album replaced by different files in a different folder is a review, not an automatic change.
- When an edition is deleted while another stays, the deleted edition's tracks are missing. Even a known recording match on the remaining edition is only a suggested alternative. Replacing a playlist entry requires an explicit edit.
- A first import and a full verification read the whole collection once. What that costs on the operator's collection is unmeasured (Q-14).
