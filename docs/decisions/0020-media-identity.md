# 0020 — Persist independent root, asset and release-track identities

**Status:** proposed decision record for media identity. The [register](README.md) governs its use.

- **Decision:** DEC-20
- **Answers:** the identity, verification and relocation part of Q-03

## Question

What evidence lets an inventory change its account of where music lives while preserving the listener's references?

## Context

One collection spans independently mounted sources (REQ-02, DEC-15). A readable directory may be what an unmount exposed. A file may be copied, retagged or replaced, and two editions may contain the same audio. A mistaken reassignment can silently change what a playlist plays (REQ-03, PP-3, EP-4). Setup on each source, reviewing every retag and waiting for every byte before browsing all cost people time (PP-10).

## Alternatives

- A source marker helps detect substitutions but requires maintaining a file on every tree. Trusting any readable directory admits bare mountpoints. A majority of old paths would reject large reorganisations.
- Following file numbers risks reuse and fails across exports. One asset per digest conflates independently curated copies. Recomputing track keys from album and position breaks references on correction. Waiting for providers conflicts with PP-1.
- Whole-file equality alone splits retags. Matching by technical properties alone misses masters of equal length. Decoded sample hashes tolerate lossless re-encoding but add codec work. Even exact samples can occur on unrelated releases.
- Requiring the same filename leaves upgrades such as MP3 to FLAC for manual repair. Matching tags anywhere in the library risks confusing editions. A visible, withdrawable representation link can restore playback without merging assets or changing history.
- One publication after hashing protects batch matching but hides the first import for an entire collection read. Issuing IDs immediately on every scan can give a moved file a second durable identity before the old location is checked. Limiting early publication to empty libraries would repeat the wait after a pod restart or when adding a second root.

## Decision

Recommend the [library design](../design/library.md). Allocate independent opaque root, asset and release-track IDs in PostgreSQL (DEC-02). Bind a root to its configured path, rebind explicitly and place nothing on the source (PP-2). With no prior occupants trust the accessible tree for positives. Otherwise require a previously occupied path still holding media, a fresh whole-file match on that tree or, after complete enumeration, a unique matching track in its previous directory under the tag criteria below. Treat no overlap, lost access or a changed mount during enumeration as unavailable. Only complete recognised walks establish absence.

At the same occupied path, retain identity across changed bytes when stream parameters and a versioned digest of encoded audio excluding tags agree, subject to conflicting whole-file move evidence. Hash native FLAC frames in the whole-file pass. Use tag-free frames for MP3 and ADTS AAC, audio samples for MP4 AAC and ALAC, and reconstructed packets excluding comments for Ogg Vorbis and Opus. Indexed formats may require additional reads. With different or unknown audio, keep replacements distinct. After move matching, recognise a unique replacement matching album, disc, position and title without conflicting evidence. Include renamed files in the same directory after complete coverage confirms absence. Add reversible links directly to every track the predecessor still represents, respecting administrator decisions. Linking only its own track would strand earlier playlists on the second upgrade. Group uncertain replacements and withdrawal by album regardless of filename. Reserve automatic moves and returns for unique one-to-one whole-file matches with complete coverage at both ends.

On every recognised walk, including interrupted imports and added roots, publish new probes in small transactions with permanent IDs and visible pending verification. Exclude moves by checking for prior digested assets of equal byte length that are still unaccounted for. Hold possible moves until comparison rules them out or final matching resolves them. Hash independently and attach results only to the same observation. Pending digests cannot establish moves. Keep published positives through interruptions. Stage changes to existing occupants for library-wide comparison and commit moves together.

## Evidence

[Syncthing's marker check](https://docs.syncthing.net/users/faq.html#i-am-seeing-the-error-message-folder-marker-missing-what-do-i-do) illustrates the unmount failure. [rsync's quick check and checksum modes](https://rsync.samba.org/ftp/rsync/rsync.1.html) illustrate the I/O trade-off. [Linux NFS cache semantics](https://man7.org/linux/man-pages/man5/nfs.5.html) limit what a metadata comparison can establish.

[FLAC metadata framing](https://www.rfc-editor.org/rfc/rfc9639.html#section-8) separates metadata from frames. [Mutagen's FLAC writer](https://github.com/quodlibet/mutagen/blob/master/mutagen/flac.py) illustrates resizing the metadata area before the audio. [Vorbis comment framing](https://xiph.org/vorbis/doc/v-comment.html) identifies a separate metadata packet. The [fixture manifest](../../internal/musicfixture/manifest.go) distinguishes exact copies, shared samples across releases, different masters and repeated positions across discs. Scan cost on the operator's collection is unmeasured (Q-14).

## Consequences

A wrong first mount or one sharing a path, file or same-directory track evidence may be imported and previous entries may appear missing. Missing assets remain eligible for return until administrative purge or retirement. A genuinely emptied source looks unavailable. Permanent turnover without overlap at the same path requires removal, explicit retirement and fresh configuration. Retags before the first digest, unsupported container layouts and re-encoding can lack equal stream evidence. A mistaken automatic link can play another rendition until withdrawn. Conflicting or incomplete track evidence can still require album review.

Initial hashing and full verification still read the entire collection. Early probes may repeat header reads. Checkpoints cost database space and a new walk on recovery but save completed reads across recognised remounts and pod replacements (DEC-19). Substitution preserving hints can escape a quick scan or resumed verification. A new full verification rereads the bytes. Backups must preserve identities, links and decisions (EP-5). Canonical reconciliation and general merge and split policy remain with DEC-03 and Q-04.

## Revisit when

Reconsider recognition if substitutions or disjoint reorganisations cause repeated outages or false absences, hashing if measured reads interfere with playback, or matching if reviewed cases show frequent false moves or an impractical volume of retag candidates.
