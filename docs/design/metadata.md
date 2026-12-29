# Library metadata

**Status:** proposed design under DEC-22, DEC-34, DEC-36 and DEC-37. Owns how evidence becomes the fields, relationships and music that people browse. [Library inventory](library.md) owns files and the continuity of assets and tracks. The [domain model](domain.md#metadata-reconciliation) defines the terms. The [roadmap](../product/roadmap.md) separates the local import from later curation and enrichment.

## What this asks of people

Nobody prepares anything. A collection is browsable as its tags describe it, and a poorly tagged album appears as its tags and folder describe it and never disappears. A listener can correct album grouping independently of any tags. Full display-field and credit correction arrive with M4. That cost is accepted for M1 in preference to guessing at credits and identities that cannot yet be reviewed or undone.

## What the listener can rely on

Each operation uses the evidence relevant to its decision. Gaps in one area leave other operations available.

| Intent | What Tonary uses |
| --- | --- |
| Find an album or artist | Titles, literal credits, artwork, dates and supported relationships. Missing credits leave the track browsable. |
| Choose a version | Ordered contents, release and transfer evidence, availability and the listener's preferences. Unknown pressing or mastering stays unknown. |
| Play the chosen music | Release tracks, positions, boundaries and authorised representations. A catalogue match is optional. |
| Understand the sound | Probed properties and the executed signal path. A gain tag is evidence of a measurement. Only playback can report whether gain was applied. |
| Discover and organise music | Resolved fields, established musical relationships, personal tags and permitted listening history. A listener can search by a description before relationships are known. |

## Tags as evidence

Inventory records the asset, observation revision, time, format and parser version with the [probe result](library.md#evidence). Preserve tag occurrences in source order with their original names and values, including repeats, unknown names, malformed entries and undecodable bytes. A map with one string per key would lose evidence. An unfamiliar tag needs no field definition or schema change.

Bound lengths, counts and picture dimensions before storing or decoding untrusted input (EP-7). Record a diagnostic if a limit prevents capture. A bad tag alone leaves the audio usable. Keep raw observations out of ordinary search results and logs. Expose only authorised fields and diagnostics.

### Built-in mappings

The library interprets stored observations according to their format. Use built-in mappings on first import, without operator setup. Each claim names its target, the observations it came from and the mapping version. Keep the rules for properties used by identity, ordering and playback with their owning domains.

| Field | Read as |
| --- | --- |
| Title, album | Text, one value |
| Artist, album artist | The literal credit text, one value |
| Artists | The separate names behind the artist credit, when the file lists them as repeated values |
| Disc number, track number | Position and total are separate. `TRACKNUMBER=3/12` gives position 3 and total 12. `TRACKTOTAL` and `TOTALTRACKS` can supply that same total. |
| Date, original date | A year, with month and day when given |
| Artist and album sort names | Text used only for ordering |
| Release type, status, edition, medium format, label, catalogue number and territory | [Classification](domain.md#release-classification) and publication claims, retained with their source |
| Identifiers from external catalogues | Keep release, release group, release track and recording identifiers distinct, scoped to their provider and entity type (PP-3) |
| Genre | Allow multiple values. Preserve a single `GENRE` and repeated `GENRES` as separate observations even when their values overlap. |

For example, in [Picard's Vorbis mappings](https://picard-docs.musicbrainz.org/en/latest/appendices/tag_mapping.html), `MUSICBRAINZ_TRACKID` refers to a recording and `MUSICBRAINZ_RELEASETRACKID` to a release track. Interpreting a tag name without its source convention could attach evidence to the wrong entity.

### Reconciliation and reinterpretation

Resolve claims about the same field on the same subject. For a single-valued field, an absent, unreadable or unexpectedly repeated tag supplies no usable value for provisional grouping. If two sources for the same total disagree, retain the conflict. Never choose whichever arrived last. Preserve the distinctions between missing, invalid and conflicting evidence even when all three leave the displayed value unknown.

With provider evidence and manual edits (DEC-03, DEC-18), keep the reason for each resolution and respect corrections and locks. A proposed association goes through the same library checks regardless of which source suggested it. The remaining precedence and override choices belong to Q-04.

When a mapping changes, reinterpret affected observations without opening the source files. Recompute derived values and indexes from the same evidence. Discard stale results if a newer observation or mapping supersedes the input. If a parser change needs information never captured, identify what needs probing again. Keep issued identifiers, explicit placement, saved choices and personal tags through reinterpretation.

### Descriptive fields and personal tags

An administrator can define a shared descriptive field with a stable identifier, display label, applicable entity, value type, multiplicity and source mappings. For example, a multi-valued text field on a release could collect `MASTERINGENGINEER` and `MASTEREDBY` under “Mastering engineer”. A text value alone does not identify an artist or establish a credit. Descriptive fields cannot redefine core properties or change playback policy.

Expose resolved fields for display, search, filters and smart playlist rules. Refer to the field by its identifier so a label change preserves saved rules. Keep field definitions and mapping choices in durable library state. Curation owns personal tags. A listener can mark one transfer “Noisy” without affecting another transfer, the release or anyone else's view.

For genres and styles, keep source values alongside any chosen vocabulary. A broader search for “Electronic” can include “French house” through “House”. Allow overlapping categories. Preserve a literal value such as `Electronica/Dance` unless the source convention or an explicit mapping explains the separator.

### Suggested mappings

Use observed field names, frequency, value types and co-occurrence to suggest aliases, types or normalisations. Show the administrator representative values, affected counts and conflicts before applying a suggested mapping. Keep it optional and reversible. A proposal can come from a deterministic rule or an [analysis provider](discovery.md#signals-and-representations). Neither can bypass reconciliation or a manual lock.

### Checking a mapping change

Use a small synthetic file with repeated genres, an unknown field, conflicting totals and a malformed comment. Check the stored occurrences and provisional values separately. With the root offline, map the unknown field and verify the new value is searchable. Reapply the mapping, undo it and check that a manual correction, a second listener's private tag and the original track reference survive.

## Releases

A directory and the embedded album fields supply initial candidates. A collection may be laid out by an importer, mirrored through several paths or entirely unorganised. The listener should never need to repair a directory or retag a file to organise the view. Use a recognisable disc folder as evidence for a parent release. Keep a file without usable tags visible by its filename.

When positions collide, test whether the evidence describes multiple encodings, a numbering restart on another disc, distinct editions or an unresolved conflict. An absent album artist cannot settle that question. Preserve raw values and independent occurrences until there is evidence to combine them. A provisional release can join an album view without changing any underlying track association.

Derive the provisional grouping again when observations change. Retain a release identifier for an unambiguous continuation, preserve explicit placement and use [the alias rules](library.md#folding) for an emptied release. A tie or a split must not redirect a saved choice to an arbitrary survivor. Check that changing enumeration order does not change the outcome.

Compare disc, side and track numbers in the context of the release. Preserve zero, absent and conflicting values separately. A second disc folder can restart track numbers even when the disc tag is missing or repeats the first disc. Keep disc partitions and use corroborated folder order in that case. Preserve a deterministic order within each partition, flag ambiguous ties and never let insertion order determine the sequence. Show the source of uncertain ordering. Test both a single directory and several disc folders presenting the same sequence. Q-16 owns the remaining choice of tie-breaks and evidence precedence.

## Recording links

The library can link a track to a [recording](domain.md#the-library) independently of album membership (DEC-36). Give the recording its own opaque identifier. For the ordinary case a track has either an established whole-track link or no link. Leave uncertain or partial relationships unresolved. Unknown tracks remain individually addressable, browsable and playable.

For [live sets and mixes](domain.md#live-sets-and-mixes), preserve the published track boundaries and literal title. A slash in a title provides no timing information and cannot establish work or sample relationships. Knowing that two performances include the same work is insufficient to group their releases or equate their recordings.

Keep the evidence for a link so the library can correct or withdraw it. Embedded identifiers are claims. A path helps find files, and the [inventory digests](library.md#evidence) identify duplicate bytes or encoded audio. None of these alone authorises merging tracks or substituting a source. Establishing a link changes which other appearances the library can find. It leaves the tracks, releases and their representations intact.

Exercise both directions with the [synthetic library](../../internal/musicfixture/manifest.go). Start with two unlinked tracks for *Still Current*. Establish their shared recording and find both the album and compilation positions. Withdraw the link from one track and verify that both original track references still resolve independently. Use the two masters of *Low Water* to check that different samples can share a recording. Add a synthetic live performance with the same title as a distinct recording.

## Album views

The library owns three independent decisions under DEC-34. It evaluates evidence about what was published, organises releases into album views and resolves a listener's preferences for playback. A listener can put two releases together without asserting a catalogue relationship. Correcting that relationship later preserves the listener's explicit placement and preferences.

Let a listener move a release to another album, keep it separate or undo a change. Preserve explicit exclusions across rescans. Uncertain releases remain directly playable.

### Track lists and sources

Within an album view, group releases by the music in listening order. This grouping leaves each release and its tracks intact. A shared track list neither establishes a release group nor authorises substituting one release for another.

- Added, omitted, reordered or substituted music changes the list, even when the titles or counts agree. Preserve repetitions and distinguish performances and mixes.
- Disc breaks, side boundaries, title spelling and small timing differences can vary while the music stays the same. Preserve each release's positions. A CD table of contents (TOC) records physical offsets and the lead-out. Use it as technical evidence.
- A pressing, remaster or different medium can offer another source for the same list. Two transfers of one pressing can sound different. Keep both selectable. Several paths or encodings of one transfer need only one listening choice.

Keep the published sequence, the contents of a particular copy and present availability separate. A copy without a hidden introduction can start differently without proving a separate issue. A missing bonus disc leaves the known tracks in place, marked unavailable. Where indexing or gaps make the contents uncertain, retain the local positions and leave equivalence open.

Preserve competing claims about the source. A folder, bit depth or catalogue number alone cannot identify a pressing or mastering. Retain every file occurrence in inventory, even when several represent one choice.

### Choosing a version

The library resolves two optional personal preferences for the [album view](web.md#album-experience).

- A **preferred track list** selects the music and order. Releases with that list remain eligible.
- A **preferred source** selects a specific release or transfer. A listener can keep a favourite rip without expressing a general preference for its format.

Honour either preference or both together. Rank only candidates that satisfy every explicit choice. If none qualifies, retain the preferences and offer specific alternatives. Losing one redundant representation can leave the chosen transfer playable. Losing that transfer requires a choice even when another copy has the same track list.

When several candidates remain, show the suggested version and why it was chosen. The matching method and default ranking remain open under Q-16. A higher rate, additional tracks or a provider match cannot override a saved choice.

**Play** uses the indicated version. Bind the request to the selected release, ordered track occurrences and any chosen transfer. If the sequence changed, return the current choice for inspection. The [queue](sessions.md#queues) retains the resolved selection independently of later imports, regrouping or preference changes.

Playing an alternative once leaves both preferences alone. Saving a choice affects future plays for that listener only. Allow undo and a return to automatic selection. Preserve the decision through rescan, restart, restore and regrouping. Anchor it in durable musical references and evidence, independent of a computed group label, rank or path. Follow a proven move. Never redirect a preference to different audio at the same path or to an arbitrary survivor of a split.

### Evidence before adoption

Use a small synthetic album with a remaster that shares its track list and a reissue that adds live performances of earlier songs. Expect one album view, two track lists and three selectable releases. Take the bonus tracks offline and verify the longer list remains intact.

For the [live album case](domain.md#live-sets-and-mixes), use two concerts issued under similar titles by the same artist. Give the first one continuous track and the second a standard release and a release with an encore. Expect two album views. Only the second offers both track lists. Keep a medley in a single published track even when its title names several works.

Choose a transfer, queue it, change the preference from a second controller, import a higher resolution copy and restart. Inspect execution inputs independently of the album card. The original queue must retain its selection. A new play must reflect the saved preference. A second user keeps their own choice. Remove the preferred copy, restore it and repeat. Verify that explicit separation survives automatic regrouping and can be undone.

## Artists

An artist exists for each name that a credit links to, whether the credit is for an album or a track.

A credit keeps its literal text and links to artists. When the file lists the separate names behind a credit, the credit links to an artist for each of them, and the joined text is not an artist. When it gives only the credit text, the credit links to one artist of exactly that name, and the text is never split on `&`, commas, `feat.` or anything else, because each of those occurs inside real names (PP-3). A collaboration tagged only as a joined string is therefore one artist in M1, which is wrong in a way the tags cannot settle.

Artists are distinct when their names differ after Unicode normalisation, trimming and case folding.

An artist's page lists the releases that credit them as album artist, then the other releases on which a track credits them. The artist list shows album artists; other credited artists are reached from tracks. `Various Artists` is an artist like any other.

An artist whose last credit disappears, because the tags changed, is kept and not listed. Renaming an artist in the tags thus creates a second artist and leaves the first unlisted. Nothing a person made refers to an artist in M1; before something does, the merge semantics of Q-04 decide how an artist follows a rename.

## Artwork

Artwork for a release comes from the front-cover picture embedded in its tracks, taking the picture most of them carry, and otherwise from an image file in the release's directory named `cover`, `folder` or `front`, which media inventory records as a source of artwork ([library.md](library.md#evidence)). A release with neither has no artwork, and the interface shows a placeholder.

Source pictures stay where they are. The server derives renditions at a small number of fixed sizes, stores them in the data directory keyed by the digest of the source picture and the rendition's parameters (DEC-21), and serves them through the authorised artwork interface ([api.md](api.md#media-and-artwork)). Renditions are derived when a release is published, so that covers remain visible while a root is unavailable. They are rebuilt from the source when lost.

## Files that are not music

A file that media inventory could not parse as audio is an asset with an error and has no track. It appears in scan status and not in the library. A file that parses and has no usable tags has a track in a release of its own, titled by its file name, so that it can be found and played.
