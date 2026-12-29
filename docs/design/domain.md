# Domain model

**Status:** conceptual model. This is not a relational schema or a required package hierarchy. Implement entities only when their semantics are needed. Preserve the distinctions relevant to correctness.

## The library

| Concept | Meaning |
| --- | --- |
| Library | The media roots an installation serves and the canonical state derived from them. An installation has one library (DEC-15). |
| Media root | An operator-configured, read-only source and its identity independent of the mount path. |
| Media location | A path within a media root and its current accessibility. |
| Media asset | One file occurrence, identified independently of its path, with technical properties and associated evidence. |
| Release group | The publication that related releases have in common, such as an album, EP or single. Membership is a catalogue claim that needs evidence. |
| Release | A specific issue of that music, with its own date, territory, label, catalogue number, media and tracks. Edition descriptions qualify a release. |
| Medium | One carrier in a release. A double LP has two media, each with two sides. |
| Format | The kind of medium, such as CD, vinyl, cassette or digital. A file codec describes the local encoding. |
| Pressing | A physical production run of a release. Two pressings can share a catalogue number. |
| Track | A positioned item on a particular release, with its title, credits and position on a medium. |
| Recording | A particular recorded performance or mix with a library-wide identity. It can appear on tracks in unrelated release groups. |
| Track list | The music in listening order, including repetitions. Different releases can share a track list while retaining their own tracks and medium boundaries. |
| Mastering | A preparation of recorded audio for distribution. A remaster can preserve the recording and track list. |
| Transfer | A particular capture or extraction of a source. Several encodings can derive from one transfer, and two transfers of the same pressing can sound different. |
| Representation | A media asset associated with a track as a file that can play it. A track can have several, such as FLAC and MP3 encodings of one transfer. |
| Album view | How a listener groups releases for browsing, even when the release group is unknown. The same view serves EPs, singles and other types. |
| Version | The listener's term for a playable choice in an album view. A selection fixes a release and running order and may specify a transfer. |
| Artist | An identifiable person, ensemble or artistic identity. |
| Credit | An attributed contribution to a track, recording, release or work, including role and credited-as name. |
| Work | An underlying composition, when relevant to identifying or browsing recordings. |
| Collection | An explicitly curated or rule-based set of releases, recordings or other entities, chosen for any purpose. |
| Browse group | A collection-like presentation that stands in for an artist in navigation; see below. |
| Playlist | A saved sequence of release tracks, including intentional repetitions and entries that become unavailable. |
| Smart playlist | A saved rule and ordering policy that evaluates to playlist entries. |

A track belongs to a particular release. Each appearance of a recording on an album, single, compilation or anthology has its own track, even when the audio is identical. Tracks preserve their own credits, order, disc number, pregaps and other boundary information when supported. Each can have multiple playable representations.

A studio performance, a live performance and a remix are distinct recordings that can share a work. A remaster can retain the original recording. A track remains playable without an identified recording or work. See [recording links](metadata.md#recording-links) for how the library represents that knowledge.

A path is a location, not an identity. A provider identifier is scoped to its provider and entity type. Internal identities survive metadata corrections and provider changes. A missing external identifier does not prevent playback or curation.

## Live sets and mixes

Track boundaries describe how a release is indexed. A continuous performance can span several tracks, and a single track can contain parts of several works. A recording can document a performance of a work, sample another recording, remix it or form part of a larger performance at an event. Preserve which relationship the evidence supports. Performing a work live does not establish that the studio recording was used.

Where known, a relationship can describe a passage within a recording. Identify which recording a time range belongs to and allow passages to overlap. Leave timing unknown when only the relationship is established. These links support discovery without splitting tracks, inventing playable items or changing what a playlist references.

Daft Punk's [*Alive 1997*](https://musicbrainz.org/release-group/8093fc8c-942c-30f3-a224-49dbc718f8e4) and [*Alive 2007*](https://musicbrainz.org/release-group/4bac3d70-deea-3d80-85c4-8be9f90558e6) are separate albums with distinct release groups. Browse them separately by default. The 12-track CD of *Alive 2007* and the edition with an encore on a second disc are different releases within the same group. The encore changes the track list.

## Release classification

Keep each claim with the thing it describes. A live EP issued as a promotional CD has all four properties at once. An artist's discography can group or filter by any of them without changing membership or credits.

| Scope | Property | Examples |
| --- | --- | --- |
| Release group | Primary type | Album, EP, single, broadcast, other |
| Release group | Additional types, any number | Live, compilation, remix, soundtrack, DJ mix |
| Release | Status | Official, promotional, bootleg |
| Release | Edition information from metadata | Deluxe, anniversary, remastered, limited edition |
| Medium | Format | CD, vinyl, cassette, digital |

Leave unknown properties unset. A live bonus recording alone says little about the type of the whole publication. A retail channel such as a web store, a medium's format and a file's encoding supply different evidence.

Use the MusicBrainz [entity model](https://musicbrainz.org/doc/MusicBrainz_Entity), [release group types](https://musicbrainz.org/doc/Release_Group/Type) and [release status](https://musicbrainz.org/doc/Release#Status) as references. The [library](metadata.md#album-views) can organise local releases and compare track lists without a provider match.

## Media observations and scanning

A scan observes a media root and its contents. Keep the root's availability and scan completion status separate from individual media availability. A failed or incomplete scan must not be treated as evidence that unobserved files were deleted. Unmounting NFS must not turn an empty underlying mountpoint into an authoritative empty library. A root is recognised from the inventory already recorded on it, and an interrupted enumeration establishes no absence (DEC-20).

Media probes gather technical properties, embedded tags, artwork and optional identity evidence. Record source, observed version, time and relevant parser information. Cheap change detection may use size, timestamps and file identity; these are hints. File hashes can identify byte-identical content, while decoded-audio hashes or fingerprints serve different purposes. None alone proves that two musical editions are interchangeable. [Library inventory](library.md) specifies root recognition, hashing, matching and the lifetime of references (DEC-20).

Relocations should preserve user state when identity is established. Ambiguous matches become reviewable candidates. A missing asset remains known and may become available again. Purging missing entries is an explicit administrative operation with defined effects on references and history.

A successful rescan converges on the same state if nothing changed. Repeated ingestion must not accumulate duplicate entities or duplicate user history. Preserve unknown or malformed tags as observations when practical; isolate corrupt files and expose per-file errors.

## Metadata reconciliation

Use these terms when following a value from its source into the library (DEC-37).

| Term | Meaning |
| --- | --- |
| Observation | What a source supplied or a probe measured, with its origin and version. An embedded tag is one occurrence of a field in a file. |
| Field | A named property with a target, value type and permitted number of values. Several source names can supply the same logical field. |
| Mapping | A rule for interpreting a source's observations as claims about a field or relationship. |
| Claim | A proposed value or association for a particular subject, traceable to its evidence and interpretation. Claims can disagree. |
| Canonical value | The library's resolution of a field or relationship given the available evidence and explicit corrections. It can remain unknown. |
| Personal tag | A listener's own classification of a specific item, such as a transfer they use for reference listening. |

The [metadata design](metadata.md#tags-as-evidence) describes how the library interprets embedded tags, reconciles claims and exposes values for use. Catalogue providers and audio analysis can supply further evidence. Personal tags belong to curation and do not establish shared catalogue facts.

Conceptual evidence includes the source identity, source record or file version, raw and normalised values, entity scope, observed time and any confidence or matching rationale. Confidence scores from different providers are not inherently comparable. Policies should be deterministic given a versioned set of inputs, except where a deliberately probabilistic provider is used to generate proposals.

Canonical values may be resolved at field or relationship level. Preserve their provenance and retain manual corrections with explicit lock or precedence semantics. Changes to identity links, merges or splits need stronger safeguards than simple display-field edits. Preserve references and give users an understandable way to undo automated changes. Avoid an all-purpose event-sourcing framework unless these requirements cannot be met more simply.

Keep a performance date, the original publication date and the date of a particular reissue separate. They can all differ without any source being wrong.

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

A static playlist is a snapshot of the listener's selection (DEC-36). Adding an album saves its ordered release tracks at that moment. Each occurrence keeps its track reference and any explicit transfer constraint. A retitle can update the displayed text and a compatible encoding can become available for the same track. Neither changes the selection.

Only an explicit edit changes the saved occurrences or their order. Keep an unavailable entry visible in place. Another appearance of its recording can be offered as a replacement. Changing an album preference, rescanning, or correcting a recording link never makes that edit. A listener can request a revised copy and keep the original.

A smart playlist saves a rule and ordering policy. Saving its result as a static playlist takes the same snapshot as a manual selection.

A queue is the ordered playback intent of a session. It is distinct from the source playlist and can be edited without mutating that playlist. The current item and the already played portion remain coherent when a smart playlist changes. Each queued occurrence has its own identity, even when the same track appears twice.

## People, permissions and listening

A user has a stable internal identity linked to a trusted authentication identity. OIDC issuer and subject form a stable external identity; email and display name are mutable attributes. Groups inform authorisation through operator-configured mappings.

Canonical library state is shared by default among the users authorised for the library. Access is granted by role and action, not per library or media root (DEC-15). Listening history, preferences, personal collections, favourites and recommendations belong to individual users. Shared playlists and browse groups need explicit ownership and access semantics. The initial household model need not imply hard multi-tenant data isolation, but all access must be authorised.

A listening event describes observed playback rather than mere queue intent; [history.md](history.md) specifies what is recorded. Record the user or explicit shared/unknown attribution, session, item, relevant release and actual played duration as available. Retries and repeated progress events must not double-count listens. Definitions of completion, skip and shared-session attribution are product decisions. Avoid treating a skip as an unconditional dislike.

## Playback terminology

A **playback engine** executes plans for a **zone**, a stable target chosen by the listener. An **endpoint** is a registered player. An **output** is a physical or logical audio sink on it. A **controller** issues commands and can disconnect without ending playback elsewhere. A **session** owns a queue and intent. Browser rendering is a separate role described by DEC-32. A **processing profile** is a saved ordered chain for an output. A **synchronisation group** coordinates zones.

See [sessions.md](sessions.md) for sessions and queues and [playback.md](playback.md) for execution by an engine. Keep endpoint-specific details out of library and discovery entities.
