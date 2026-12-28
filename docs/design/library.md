# Library inventory and identity

**Status:** proposed design under [DEC-20](../decisions/0020-media-identity.md). Owns root verification, scan evidence, relocation and the lifetime of [media and musical references](domain.md).

## Recognising a source

An administrator assigns each root a random UUID once. Store it in PostgreSQL and configure it alongside the current absolute path. The operator places a regular file named `.media-root` containing that UUID on the source before exposing it read-only. Tonary only reads it (PP-2). A path change with the same UUID rebinds the root. Removing configuration makes it unavailable and retains its inventory. A different source gets a fresh UUID even at a familiar path.

Reject duplicate IDs and overlapping configured trees. Use one root per independently mounted tree, with no traversal into nested mounts or through symlinks. Open files relative to the verified directory and confine reads to it. A marker in the underlying mountpoint, a separately mounted marker or a clone retaining the UUID defeats the check. The operator keeps it on the same volume as the music and changes it on independent copies. It distinguishes accidental substitutions, and carries no authority to grant access.

Check the marker before walking and again through the configured path before publishing, checking that the path still opens the same directory and mount as the held handle. A missing, unreadable, malformed or mismatched marker, changed binding or inaccessible directory means **unavailable**. Report the reason and suppress access through that binding. Thus a bare empty mountpoint fails even on first use. A complete walk finding only the correct marker means **available with zero files**. This distinction would be lost with a minimum file count or a successful directory open alone.

## What a scan establishes

Media inventory serialises library scans (DEC-10). Stage observations by run, root and exact relative path in application storage. Keep scan progress, completion, root availability and per-file diagnostics separate from the inventory. Bound concurrent reads and buffer sizes, honour cancellation between reads and stop scheduling work on cancellation. A blocked filesystem call can delay completion.

| Evidence considered | Use and cost over NFS |
| --- | --- |
| Byte length, modification and change times at reported precision, device and inode where available | One metadata comparison per file, potentially a network lookup. File numbers can be reused or change on remount. Ignore access time. |
| Length and SHA-256 of all file bytes, including tags, with algorithm recorded | Evidence of byte equality. One full sequential read for hashing each new or changed file, up to the whole collection on import. Compute locally with bounded memory. |
| Probe version, technical fields, tags and errors with source and observation time | Evidence for browsing and review. Header reads can be cheap, validation may require a full pass. |
| Decoded sample hash and acoustic fingerprint | Neither computed nor stored for matching. Decoding adds CPU and requires reading the encoded audio. Equal samples survive some retags but also occur on unrelated releases. |

Reuse a successful observation only at a continuously present location with unchanged hints, binding and observation algorithms. Recheck bytes after a gap, rebind, failed read or hint change and on an administrator-requested full verification. A quick scan can miss a replacement preserving all hints or hidden by NFS caching. It continues the prior observation and supplies no new proof of equality. Full verification bypasses hint reuse. Never infer a move from hints.

Read and probe the same opened regular file. Check length, hints and the path's binding again after reading. A short read, I/O error or detected concurrent change leaves that location unresolved and unavailable for matching or playback. Retain its prior association and block automatic moves for that digest until resolved. Retry on a subsequent scan. A stable but corrupt file is present with its digest and probe error. Keep usable fields and isolate invalid tags. A parse failure need not invalidate enumeration.

A failed directory walk, lost root verification or incomplete coverage cannot establish absence. Discard that root's staged inventory, retain diagnostics and leave prior identities and locations intact. In particular, a skipped subtree cannot certify removals. On cancellation or crash discard unpublished work and restart from committed observations. Publish complete roots together in one transaction after checking configuration is still current. Keep filesystem I/O outside the transaction. A failed commit exposes no partial moves. Repeat scans reuse unchanged observations, errors, links and candidates without timestamp churn in library data. Run progress can change independently.

## Matching across the library

Allocate an opaque asset ID per independently observed file occurrence, including separate copies and hard links. Keep location history. Only one asset occupies a location at a time. Resolve the complete batch against the previous inventory before allocating new IDs, independent of root or directory order.

1. Continue the current asset at the same root ID and relative path for a reused observation or equal verified bytes. A different digest ends that occupancy even if the inode survived. Treat the displaced asset as absent there and the replacement as an incoming file. This also handles two files exchanging names.
2. Mark an old location missing only on confirmed absence or displacement. For each length and digest compare **all** nonpurged previous assets, including missing and offline ones, with all resulting occurrences across roots. Restore or move the old ID automatically only for one previous asset and one incoming occurrence with freshly verified bytes, when the prior location is confirmed vacant of that asset or this is its verified return there. Require complete current coverage of the source and destination. An unresolved prior occupant cannot be displaced by inference.
3. Keep existing copies in place. A return after confirmed absence follows the same uniqueness rule even at the former path. Give every remaining incoming occurrence its own ID. A still-present original and a new copy are distinct. With two old copies and one renamed, even a single unmatched pair goes to review. An offline source and a matching arrival elsewhere also stay distinct. A later scan cannot silently combine already assigned IDs.

A unique copy followed by removal of the original between scans is indistinguishable from a move. Treat it as continuity, retaining the old and new locations and matching reason. No walk provides a snapshot across changing exports. Reconcile subsequent observations using the same rules.

Record review candidates for ambiguous digest matches, a changed file at the old path, and missing assets with the same nonempty album, disc, position and title tags as an arrival. Compare literal values and require one value per field. Group by evidence to avoid storing every pair of duplicates. Show the competing IDs, locations, availability, versions, matching and conflicting evidence and reason. A rename plus retag without common evidence can remain unrelated. Neither a similar name nor an external identifier transfers state.

## Release tracks and references

Library reconciliation assigns a durable opaque track ID on first usable import of each distinct asset, with a persistent association to its provisional release and observed disc and position. For initial grouping use matching unambiguous album, album artist and date tags within one directory, taking the parent for numbered `Disc N` directories with a matching disc tag. Keep uncertain groups separate, using a provisional single-item release when evidence is absent or contradictory. Allocate release IDs once. Grouping hints apply only on initial assignment. Equal positions can coexist and sort by track ID within the same disc and position. Missing numbers sort last. Never derive IDs from those fields.

Rescans follow the stored asset association, including after a move. Correcting a title, order or release assignment preserves the track ID and manual locks. The same recording on an album and compilation gets distinct tracks. A track can have several explicitly associated representations. Keep each playlist or queue occurrence's track ID and optional asset preference, and the actual track, release and asset IDs on listening facts. Inventory never rewrites those records (EP-1, EP-5).

An administrator can reject a candidate or confirm an additional representation for the old track. Confirmation adds an explicit track-to-asset link, retaining both original identities and any references already made to the new track. It neither merges tracks nor overwrites metadata. Allow withdrawal of that link. Persist decisions with actor, evidence versions and reason, suppress repeated proposals for unchanged rejected evidence and refuse stale decisions. Keep these operations and purge behind server-side administrator checks (PP-8, PP-9).

Missing assets remain eligible for return indefinitely. Resolve through available linked representations only. Keep unresolved entries visible and history intact. An explicit purge targets a specified missing asset after a complete scan of its available source confirms absence. Serialise both review and purge with scans and recheck eligibility and version in the transaction. Refuse offline, unresolved or returned assets. Retire the asset from matching, candidates and playable inventory, and discard rebuildable caches. Retain a permanent tombstone with ID, last identification evidence, track links and audit provenance. Preserve corrections, locks, playlist order, preferences and private history. Rediscovery after purge starts a fresh identity and cannot reclaim the retired ID. Purge never touches source files.

## Implementation references

[Scan and persist the inventory (#8)](https://github.com/tonary-dev/tonary/issues/8) uses the [generated fixture (#5)](https://github.com/tonary-dev/tonary/issues/5) and [PostgreSQL migrations (#7)](https://github.com/tonary-dev/tonary/issues/7). [Library reads (#9)](https://github.com/tonary-dev/tonary/issues/9) expose the stable IDs and root status.
