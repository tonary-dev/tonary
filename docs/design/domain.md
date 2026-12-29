# Domain model

**Status:** conceptual model. This is not a relational schema or a required package hierarchy. Implement entities only when their semantics are needed. Preserve the distinctions relevant to correctness.

## The library

| Concept | Meaning |
| --- | --- |
| Library | The media roots an installation serves and the canonical state derived from them. An installation has one library (DEC-15). |
| Media root | An operator-configured, read-only source and its identity independent of the mount path. |
| Media location | A path within a media root and its current accessibility. |
| Media asset | One file occurrence, identified independently of its path, with technical properties and associated evidence. |
| Representation | A media asset associated with a track as a file that can play it. A track can have several. |
| Track | A positioned item on a particular release, with its title and credits. |
| Recording | A particular recorded performance or mix, potentially appearing on multiple releases. |
| Release | A specific issued edition of a body of music, with its track sequence, media and edition metadata. |
| Release group | A factual relationship between editions of an album or single, when established. |
| Album view | A browsable grouping of releases. It can express how a listener organises their collection even when a factual release group is unknown. |
| Transfer | A particular capture or extraction of a source. Several encodings can derive from one transfer, and two transfers of the same pressing can sound different. |
| Version | A listening choice within an album. It fixes a release and running order and may specify a transfer. |
| Artist | An identifiable person, ensemble or artistic identity. |
| Credit | An attributed contribution to a track, recording, release or work, including role and credited-as name. |
| Work | An underlying composition, when relevant to identifying or browsing recordings. |
| Collection | An explicitly curated or rule-based set of releases, recordings or other entities, chosen for any purpose. |
| Browse group | A collection-like presentation that stands in for an artist in navigation; see below. |
| Playlist | An ordered sequence of playable musical items, with intentional repetitions permitted. |
| Smart playlist | A saved rule and ordering policy that evaluates to playlist entries. |

A media asset can be playable independently of an identified recording or release. One release track may have multiple playable representations, while the same recording may appear on multiple releases with different mastering. Do not collapse editions solely because they share a recording identifier. Tracks preserve release context and order, including disc number, pregaps and other boundary information when supported.

A path is a location, not an identity. A provider identifier is scoped to its provider and entity type. Internal identities survive metadata corrections and provider changes. A missing external identifier does not prevent playback or curation.

MusicBrainz's entity model is a useful reference for recordings, works, releases, release groups and credits. Its vocabulary and external IDs do not define all internal semantics: <https://musicbrainz.org/doc/MusicBrainz_Entity>.

## Media observations and scanning

A scan observes a media root and its contents. Keep the root's availability and scan completion status separate from individual media availability. A failed or incomplete scan must not be treated as evidence that unobserved files were deleted. Unmounting NFS must not turn an empty underlying mountpoint into an authoritative empty library. A root is recognised from the inventory already recorded on it, and an interrupted enumeration establishes no absence (DEC-20).

Media probes gather technical properties, embedded tags, artwork and optional identity evidence. Record source, observed version, time and relevant parser information. Cheap change detection may use size, timestamps and file identity; these are hints. File hashes can identify byte-identical content, while decoded-audio hashes or fingerprints serve different purposes. None alone proves that two musical editions are interchangeable. [Library inventory](library.md) specifies root recognition, hashing, matching and the lifetime of references (DEC-20).

Relocations should preserve user state when identity is established. Ambiguous matches become reviewable candidates. A missing asset remains known and may become available again. Purging missing entries is an explicit administrative operation with defined effects on references and history.

A successful rescan converges on the same state if nothing changed. Repeated ingestion must not accumulate duplicate entities or duplicate user history. Preserve unknown or malformed tags as observations when practical; isolate corrupt files and expose per-file errors.

## Metadata reconciliation

A provider makes an observation or candidate claim about an entity or relationship. The reconciliation domain interprets these observations to establish canonical values and associations. Embedded tags are the first such source, and [metadata.md](metadata.md) specifies how they are read until others exist (DEC-22).

Conceptual evidence includes the source identity, source record or file version, raw and normalised values, entity scope, observed time and any confidence or matching rationale. Confidence scores from different providers are not inherently comparable. Policies should be deterministic given a versioned set of inputs, except where a deliberately probabilistic provider is used to generate proposals.

Canonical values may be resolved at field or relationship level. Preserve their provenance and retain manual corrections with explicit lock or precedence semantics. Changes to identity links, merges or splits need stronger safeguards than simple display-field edits. Preserve references and give users an understandable way to undo automated changes. Avoid an all-purpose event-sourcing framework unless these requirements cannot be met more simply.

For example, a release's date can have distinct edition and original-release values. The system should represent the distinction before ranking sources. Conflicting values referring to different semantics are not necessarily errors.

External metadata services (e.g. MusicBrainz, Discogs or acoustic identification) are adapters. Respect provider rate limits, attribution and data-retention terms. A disabled, rate-limited or failing adapter cannot prevent the use of known local media.

## Artist identity and browsing groups

Factual credits and the listener's preferred navigation are separate.

A collaborative recording credited to `Artist A & Artist B` may have two individual artist credits, a distinct collaboration identity or incomplete evidence of either. Store the literal credited text and structured relationships where established. Do not assume that splitting on `&`, commas or `feat.` produces correct identities: those characters can be part of real artist names.

A browse group is a tentative presentation concept, and "browse group" is the working term for it in code and documents until Q-05 settles the public name. It might contain an artist's own releases, aliases, contributions, collaborations and explicitly included side projects. A group can overlap another group. Moving a release between browse groups must not rewrite its release artist or credits.

Proposed group semantics:

- Explicit membership, exclusions and relationships that can be evaluated as rules.
- Shared defaults with personal overrides where appropriate; clear scope and ownership.
- Suggestions from trusted metadata or AI with reasons; reversible approval and rejection.
- Stable group identity, independent of its display name.
- Readable, bounded membership evaluation; no arbitrary code execution or unbounded graph recursion.

Example: a listener may group Four Tet's work with a side project and selected collaborations while still being able to browse individual collaborators independently. That view is an editorial choice, not evidence that all the artists are the same identity.

The exact user interface, group terminology, default grouping and rule expressiveness require experimentation. Begin with explicit album membership and a small set of useful rules rather than a universal graph-query language.

## Playlist and queue semantics

A playlist references musical items with a stable identity and optionally a preferred release or asset. A deterministic resolution policy selects a playable representation when possible. Keep unresolved entries visible instead of silently dropping them. Static playlists preserve order and intentional duplicates; smart playlists store a rule and defined ordering, not merely its latest result.

A queue is the ordered playback intent of a session. It is distinct from the source playlist and can be edited without mutating that playlist. The current item and the already played portion remain coherent when a smart playlist changes. Each queued occurrence has its own identity, even when the same track appears twice.

## People, permissions and listening

A user has a stable internal identity linked to a trusted authentication identity. OIDC issuer and subject form a stable external identity; email and display name are mutable attributes. Groups inform authorisation through operator-configured mappings.

Canonical library state is shared by default among the users authorised for the library. Access is granted by role and action, not per library or media root (DEC-15). Listening history, preferences, personal collections, favourites and recommendations belong to individual users. Shared playlists and browse groups need explicit ownership and access semantics. The initial household model need not imply hard multi-tenant data isolation, but all access must be authorised.

A listening event describes observed playback rather than mere queue intent; [history.md](history.md) specifies what is recorded. Record the user or explicit shared/unknown attribution, session, item, relevant release and actual played duration as available. Retries and repeated progress events must not double-count listens. Definitions of completion, skip and shared-session attribution are product decisions. Avoid treating a skip as an unconditional dislike.

## Playback terminology

A **playback engine** executes plans for a **zone**, a stable target chosen by the listener. An **endpoint** is a registered player. An **output** is a physical or logical audio sink on it. A **controller** issues commands and can disconnect without ending playback elsewhere. A **session** owns a queue and intent. Browser rendering is a separate role described by DEC-32. A **processing profile** is a saved ordered chain for an output. A **synchronisation group** coordinates zones.

See [sessions.md](sessions.md) for sessions and queues and [playback.md](playback.md) for execution by an engine. Keep endpoint-specific details out of library and discovery entities.
