# Library metadata

**Status:** proposed design for M1 under DEC-22 and DEC-34. Owns how the evidence about a file becomes the releases, tracks, artists and artwork that people browse. Provider evidence, corrections and locks join it in M4 (DEC-03, DEC-18); until then embedded tags are the only source. [library.md](library.md) owns the files and the identity of assets and tracks, and [domain.md](domain.md) defines the terms.

## What this asks of people

Nobody prepares anything. A collection is browsable as its tags describe it, and a poorly tagged album appears as its tags and folder describe it and never disappears. A listener can correct album grouping independently of any tags. Full display-field and credit correction arrive with M4. That cost is accepted for M1 in preference to guessing at credits and identities that cannot yet be reviewed or undone.

## Tags as evidence

Media inventory stores what a probe found in a file as an observation: every tag as written, in order, including repeats, unknown names and values that are not valid text. This design reads the fields below from that observation, by the names each tag format gives them, and ignores the rest without discarding it.

| Field | Read as |
| --- | --- |
| Title, album | Text, one value |
| Artist, album artist | The literal credit text, one value |
| Artists | The separate names behind the artist credit, when the file lists them as repeated values |
| Disc number, track number | A number; a total written after a slash is kept apart |
| Date, original date | A year, with month and day when given |
| Artist and album sort names | Text used only for ordering |
| Medium, label, catalogue number and territory | Claims about a release, retained with their source |
| Identifiers from external catalogues | Corroborating evidence only (PP-3) |

A field that is absent, repeated where one value is expected, or unreadable is missing for the purposes below, and the raw values remain visible as evidence. Tags, pictures and file names are untrusted input: lengths, counts and picture dimensions are bounded before anything is stored or decoded (EP-7).

Tag-derived values follow the observations. Identifiers, manual grouping decisions and personal preferences are durable. Issued identifiers keep resolving even after a change to the displayed values.

## Releases

A directory and the embedded album fields supply initial candidates. A collection may be laid out by an importer, mirrored through several paths or entirely unorganised. The listener should never need to repair a directory or retag a file to organise the view. Use a recognisable disc folder as evidence for a parent release. Keep a file without usable tags visible by its filename.

When positions collide, test whether the evidence describes multiple encodings, a numbering restart on another disc, distinct editions or an unresolved conflict. An absent album artist cannot settle that question. Preserve raw values and independent occurrences until there is evidence to combine them. A provisional release can join an album view without changing any underlying track association.

Derive the provisional grouping again when observations change. Retain a release identifier for an unambiguous continuation, preserve explicit placement and use [the alias rules](library.md#folding) for an emptied release. A tie or a split must not redirect a saved choice to an arbitrary survivor. Check that changing enumeration order does not change the outcome.

Compare disc, side and track numbers in the context of the release. Preserve zero, absent and conflicting values separately. A second disc folder can restart track numbers even when the disc tag is missing or repeats the first disc. Keep disc partitions and use corroborated folder order in that case. Preserve a deterministic order within each partition, flag ambiguous ties and never let insertion order determine the sequence. Show the source of uncertain ordering. Test both a single directory and several disc folders presenting the same sequence. Q-16 owns the remaining choice of tie-breaks and evidence precedence.

## Album views

Most visits should take one action. **Play** uses the listener's preferred version, or a suggested version when they have never chosen one. The listener should be able to tell what will play. The [interaction design](web.md#album-experience) remains open under Q-18. Never ask them to organise their files or choose again just because another copy arrived.

### What a version means

Organise listening choices along independent dimensions. A different file is weak evidence of a different listening choice. Two pressings of the same album can have the same sequence and a different sound. Two versions with twelve items can contain different music.

| Question | Evidence | Effect |
| --- | --- | --- |
| Is this the same album? | Credits, album title, relationships, ordered recording overlap, explicit grouping | Browse together without merging credits, editions or tracks. Keep a similarly named unrelated release separate. |
| What will I hear, in what order? | Ordered tracks, substitutions, hidden introductions, extras, repeats, disc and side boundaries | Describe meaningful differences from the usual version. Preserve the exact local sequence even when tags disagree. |
| Which issue is this? | Medium, pressing, catalogue, territory, date, label and supporting identifiers | Keep distinct claims and conflicts. Never infer a pressing from bit depth, a folder or a catalogue match alone. |
| Which copy sounds right to me? | Transfer, source notes, listener preference and audio evidence | Allow a particular transfer to be preferred even when two rips claim the same pressing. A listener can distinguish a noisy rip without rejecting every vinyl copy. |
| Which files can reproduce my choice? | Availability, equivalent content, codec, rate, channels and endpoint policy | Let playback select a compatible representation only within the selected choice. Preserve every location in inventory. |

These comparisons describe observable distinctions. They do not require five new tables or a complete recording graph. Begin with stable release, track and asset references, ordered local observations and a reversible album view. Retain enough provenance to display competing claims about one transfer. Preserve a chosen transfer across a proven move. Never silently transfer that preference to different audio at the same path.

### Matching

Inventory establishes occurrences and reports evidence. The library derives provisional releases, compares candidate versions and holds the resulting view. Use album and artist evidence, supported catalogue relationships and ordered track overlap to find candidates. Compare the content and order separately. Preserve raw titles alongside normalised comparisons. A spelling change or a featured credit can change text without changing the recording. An extra track, reordered pair or replacement at the same position can change playback even when the title and total count agree.

Generate a difference from aligned sequences, preserving repeats. Show an extra introduction only when there is evidence of an actual opening item. A zero track number, a known album name or a hidden-track label alone cannot justify dropping audio. When the comparison is uncertain, show the actual positions and leave the interpretation open. The same programme split over two discs can still be the same listening order. A different disc partition remains visible in details.

Keep membership, matching release facts and matching audio independent. Equal file observations can reduce visual clutter while preserving all locations. Different pressings tagged onto the same audio deserve a visible discrepancy in details. A stored checksum is a hint. Do not infer verified signal equivalence from tags. Avoid merging a whole group solely because each new candidate resembles one member. Preserve negative decisions across rescans.

Q-16 selects the first rule and thresholds. Test a conservative rule based on corroborated release-group evidence or strong artist, title and sequence agreement against a rule admitting partial sequence overlap. Measure false groups, missed groups, wrong running orders, hidden distinct transfers and interventions per album separately. For ordinary cases prefer reversible grouping. Let a listener move a release to another album, keep it separate or undo a change. Never require review before listening. Keep uncertain releases directly playable.

### Choosing a version

Make each meaningfully different choice accessible. Describe differences in listening terms first, such as “starts without the introduction”, “adds a bonus disc” or “two tracks change places”. Show source medium beside a choice when known. Let the listener inspect alternative pressings, transfers and format evidence. Keep raw locations in administrator diagnostics.

- Playing an alternative once queues that sequence. Repeated plays alone never change the saved choice.
- Saving a preference changes future plays for this listener. Leave the current queue and other listeners alone. Allow undo and a return to automatic selection.
- Playing the album uses the indicated choice. If it becomes unavailable, retain the preference and offer specific alternatives. Never switch to different music silently.

With no saved preference, try a complete playable sequence with good evidence and a stable tie-break. Evaluate that against an alternative that also favours lossless copies. A higher rate, additional tracks, match status or particular medium is never sufficient to displace a deliberate preference. A new import cannot reorder a queued album. Give no implicit weight to a user's past skips in the first version.

Keep the saved choice independent of future default ranking. Bind the play request to the version the listener saw, including a specific transfer where selected. If its sequence changed, return the difference and offer the current choice. An unavailable preferred transfer is distinct from the absence of one redundant file. Store the actual release, track occurrences and transfer constraints in the queue. A preference should survive a rescan, restart, restore and regrouping without leaking between accounts.

### Evidence before adoption

Use synthetic fixtures with distinct sample patterns. Include two versions of equal length with one substitution and two swaps, an extra opening item tagged both zero and one, an extra disc, the same sequence on two media and two transfers of one pressing. Add a copy at another path and an unrelated namesake. Show that the number of album cards, selectable sequences, distinct transfers and file occurrences can all differ.

Choose a transfer, queue it, change the preference from a second controller, import a higher resolution copy and restart. Inspect actual execution inputs independently of the album card. The original queue must retain its selection. A new play must reflect the saved preference. A second user keeps their own choice. Remove the preferred copy in the fixture, restore it and repeat. Verify that explicit separation survives automatic regrouping and can be undone.

General recording relationships remain under Q-04. Q-16 must also define who can edit shared membership, how personal exceptions interact with it and which changes retain the selected version's identity.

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
