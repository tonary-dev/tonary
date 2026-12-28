# 0020 — Persist independent root, asset and release-track identities

**Status:** proposed decision record for media identity. The [register](README.md) governs its use.

- **Decision:** DEC-20
- **Answers:** the identity, verification and relocation part of Q-03

## Question

What evidence lets an inventory change its account of where music lives while preserving the listener's references?

## Context

One collection spans independently mounted sources (REQ-02, DEC-15). A readable directory may be what an unmount exposed. A file may be copied, retagged or replaced, and two editions may contain the same audio. A mistaken reassignment can silently change what a playlist plays (REQ-03, PP-3, EP-4).

## Alternatives

- Trust the configured path or a nonempty listing. This needs no setup but accepts an unrelated mount and cannot distinguish genuine removal of the last file. A filesystem identifier alone also fails to distinguish subdirectories on one export.
- Follow file numbers. This saves reads for renames within one filesystem but cannot follow a copy across exports and risks reuse after deletion.
- Use one asset per digest. This simplifies deduplication but removes the distinction between independently curated copies. Decoding before hashing additionally costs codec work and can discard the very tag differences that distinguish editions.
- Recompute track keys from album and position. This makes a correction to a disc number change the target of durable references. Waiting for provider IDs also conflicts with PP-1.

## Decision

Recommend the [library design](../design/library.md). Keep opaque IDs in PostgreSQL (DEC-02). The operator supplies a distinct marker on each source, read only by Tonary (PP-2). Pay for a full byte digest on import so that a move can be recognised even after the old file is gone. Use it for continuity under a one-to-one rule. Keep musical references on separately allocated release tracks.

## Evidence

[Syncthing's marker check](https://docs.syncthing.net/users/faq.html#i-am-seeing-the-error-message-folder-marker-missing-what-do-i-do) illustrates the unmount failure. [rsync's quick check and checksum modes](https://rsync.samba.org/ftp/rsync/rsync.1.html) illustrate the I/O trade-off. [Linux NFS cache semantics](https://man7.org/linux/man-pages/man5/nfs.5.html) limit what a metadata comparison can establish.

The [fixture manifest](../../internal/musicfixture/manifest.go) distinguishes an exact copy, shared samples across releases, different masters and repeated positions across discs. These are counterexamples to simpler keys. The cost of initial hashing on the operator's collection is unmeasured (Q-14).

## Consequences

The operator must keep the marker with the source and unique among independently managed trees. Initial scans and full verification read the entire collection. Checkpoints cost temporary database space proportional to the observations and a fresh directory walk on recovery, but save completed hashing and probing when the binding, size, timestamps and algorithms still match. A verified remount at the same path preserves this benefit across pod replacements (DEC-19). Ignoring device and inode changes between walks means a replacement preserving size and timestamps can escape a quick scan or resumed verification. A new full verification reads the bytes again. Partial walks make readable files visible while deferring absence and automatic moves. Permanently lost roots require explicit administrative retirement. Retags and ambiguous copies can require review. Backups must preserve identities, links and decisions (EP-5). This leaves canonical reconciliation and general merge and split policy to DEC-03 and Q-04.

## Revisit when

Reconsider verification if sources cannot carry a marker, hashing if measured reads interfere with playback, or matching if reviewed cases show frequent false moves or an impractical volume of retag candidates.
