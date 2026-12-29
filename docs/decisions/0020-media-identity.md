# 0020 — Persist independent root, asset and track identities

**Status:** proposed decision record for media identity. The [register](README.md) governs its use.

- **Decision:** DEC-20
- **Answers:** the identity, verification and relocation part of Q-03

## Question

What evidence lets an inventory change its account of where music lives while preserving the listener's references, without asking the operator to prepare the storage or the listener to wait for it?

## Context

One collection spans independently mounted sources (REQ-02, DEC-15). A readable directory may be what an unmount exposed. A file may be copied, retagged, renamed or replaced by a better copy, and two editions may contain the same audio. A mistaken reassignment can silently change what a playlist plays (REQ-03, PP-3, EP-4).

Those risks are weighed against what a safeguard costs every time (PP-10). Setup on each source, a review for every retagged track and a library that stays empty until every byte has been read are each a cost paid by everyone, to prevent a mistake that is rare and that can be seen and undone.

## Alternatives

**Recognising a root.**

- A marker file placed by the operator detects a substituted mount reliably, and requires maintaining a file on every tree before anything works.
- Trusting any directory that opens needs nothing, and reads an unmounted share as an emptied collection.
- Requiring most recorded paths to be present rejects a wrong mount, and also rejects an ordinary large reorganisation.
- Requiring one recorded path or file to be present needs nothing from the operator and rejects an empty or unrelated tree. A tree that shares one path or file with the recorded one passes.

**Following a file.**

- File numbers are reused and do not survive a copy to another export.
- One asset per whole-file digest follows a move, conflates copies that are curated separately and loses the asset on every retag.
- A digest of the encoded audio, excluding tags, also follows a retag at the cost of parsing each container. Re-encoding changes it.
- A digest of decoded samples survives re-encoding, costs a full decode of the collection and still recurs across unrelated releases.
- Technical properties alone cost nothing and cannot tell a different master of the same length.

**Keeping references.**

- References held by the asset break whenever the file is replaced by a better copy.
- Track keys recomputed from album and position change when a position is corrected.
- A track allocated for every new file, linked afterwards to the track it replaced, keeps every identity apart. It leaves two tracks per replaced file in the album, needs the links carried forward at each further replacement, and finds nothing when the copy arrived before the original left.
- A track with several representations, which a new file joins when its location and tags single the track out, keeps one track per piece of music whatever the order of events. A wrong join plays another rendition of the same title until it is separated.

**Publishing a scan.**

- Publishing once, after every file is hashed, makes matching simple and keeps a first import empty for as long as the collection takes to read.
- Publishing new files as they are probed only while nothing recorded has changed or gone shows a first import at once. After the first deleted file it hides every later addition until that addition is hashed, and it still gives a second identity to a file moved off a root that was unavailable at the time.
- Publishing every new file as it is probed, and bringing identities together when the bytes show that two are one, shows music at once in every case. It needs identifiers that can become aliases, and it shows a moved file as new until its bytes have been read.

## Decision

Recommend the [library design](../design/library.md). Allocate independent opaque root, asset and track identifiers in PostgreSQL (DEC-02). Bind a root to its configured path, rebind it only on the operator's instruction and place nothing on the source (PP-2). Recognise a root that has recorded files by one witness among them, treat a root without one as unavailable, and accept absence only where a recognised root was enumerated.

Publish after probing. Equal bytes or equal encoded audio can establish a unique asset move. A different release position or another surviving representation requires a separate library decision. Keep the identities independent until its conditions hold.

Hold references on tracks. Follow [track continuity](../design/library.md#continuity-of-tracks) and [folding](../design/library.md#folding). Preserve explicit decisions and review ambiguous cases as a group. An album view is independent of these changes.

## Evidence

[Syncthing's marker check](https://docs.syncthing.net/users/faq.html#i-am-seeing-the-error-message-folder-marker-missing-what-do-i-do) illustrates the unmount failure. [rsync's quick check and checksum modes](https://rsync.samba.org/ftp/rsync/rsync.1.html) illustrate the I/O trade-off. [Linux NFS cache semantics](https://man7.org/linux/man-pages/man5/nfs.5.html) limit what a metadata comparison can establish. [MusicBrainz keeps the identifiers of merged entities as redirects](https://musicbrainz.org/doc/Merging_Recordings), which is the precedent for aliases.

[FLAC metadata framing](https://www.rfc-editor.org/rfc/rfc9639.html#section-8) separates metadata blocks from audio frames, and [Vorbis comment framing](https://xiph.org/vorbis/doc/v-comment.html) puts comments in a packet of their own. The [fixture manifest](../../internal/musicfixture/manifest.go) distinguishes exact copies, shared samples across releases, different masters and repeated positions across discs; these are counterexamples to simpler keys.

Nothing here has been measured. The cost of enumeration and of initial hashing on the operator's collection is unknown (Q-14), and so is how often the joining rule is wrong on a real collection.

## Consequences

The operator configures paths and nothing else. A wrong first mount, or a tree sharing one path or file with the recorded one, is imported, and the recorded files appear missing until the mount is restored. A source emptied entirely looks unavailable, and a root replaced wholesale under new folder names needs removal, retirement and fresh configuration.

New music is browsable as it is probed, on every scan. A moved file is new music until its bytes are read, and what referred to it is missing for that time; after a reorganisation of the whole collection that is as long as the collection takes to read. Initial hashing and full verification read everything once. A replacement that preserves length and timestamps escapes a quick scan.

Exercise copies, retags, replacement, renames, partial moves and identical audio on distinct releases. A plausible but incorrect reassignment must be observable and reversible before it can be automatic.

Inventory and library resolve their own aliases. Consumers ask the owner to resolve references. Preserve all evidence and decisions through restore (EP-5). General merge and split policy remains with DEC-03 and Q-04.

## Revisit when

Reconsider recognition if substitutions or wholesale reorganisations cause repeated outages or false absences, hashing if measured reads interfere with playback, immediate publication if music shown as new and then folded confuses more than it helps, and the joining rule if separated tracks show that it joins wrongly more than rarely.
