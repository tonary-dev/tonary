# Library metadata

**Status:** proposed design for M1 under DEC-22. Owns how the evidence about a file becomes the releases, tracks, artists and artwork that people browse. Provider evidence, corrections and locks join it in M4 (DEC-03, DEC-18); until then embedded tags are the only source. [library.md](library.md) owns the files and the identity of assets and tracks, and [domain.md](domain.md) defines the terms.

## What this asks of people

Nobody prepares anything. A collection is browsable as its tags describe it, and a poorly tagged album appears as its tags and folder describe it and never disappears. Where the tags are wrong the library is visibly wrong in the same way, and stays so until the tags are fixed or, from M4, the entry is corrected in Tonary. That cost is accepted for M1 in preference to guessing at credits and identities that cannot yet be reviewed or undone.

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
| Identifiers from external catalogues | Kept as evidence. They decide nothing in M1 (PP-3) |

A field that is absent, repeated where one value is expected, or unreadable is missing for the purposes below, and the raw values remain visible as evidence. Tags, pictures and file names are untrusted input: lengths, counts and picture dimensions are bounded before anything is stored or decoded (EP-7).

Everything in this document is derived from current observations and is derived again when they change. Identifiers are the exception: a release, track or artist keeps its identifier however its displayed values change, and an identifier that was ever issued keeps resolving.

## Releases

A release is the files in one directory that carry the same album. Files in subdirectories named as discs, such as `Disc 2` or `CD1`, count as files of the parent directory. Where two files of one album claim the same disc and track number, the directory holds different albums of one name, and they are divided by album artist as well. A file without an album is a release of its own.

The folder comes first because it is what a collector controls directly, and the album tag divides it because a folder sometimes holds several things. Album artist does not divide an album unless positions collide, since an album artist missing from some tracks is the commonest inconsistency in real tags. Grouping by tags alone across the library was rejected: it merges editions that the collector keeps in separate folders.

The rule errs towards separate releases, because the two mistakes are not alike. An album split by a misspelt tag is put right by correcting the tag, and nothing can put right two albums merged into one until releases can be edited (M4).

Grouping follows the tags. When files arrive or tags change, the directory is grouped again from the files in it now, so the result does not depend on the order in which files appeared. A group keeps the release that most of its tracks already belong to: retitling an album keeps its release, correcting one track's album moves that track, and tagging a folder of untagged files brings their releases together. A release left without tracks becomes an alias of the release its tracks went to, as in a [fold](library.md#folding), so its identifier still resolves. A track keeps its identifier throughout. From M4, a track that a person has placed in a release is no longer moved by its tags.

The same album in two folders is two releases: they are two editions, or two copies whose difference is for a person to judge.

A release displays the album title, album artist and date that most of its tracks carry, with ties broken by the lowest track position. Disagreeing values are kept as conflicts on the release. Tracks are ordered by disc number, then track number, with missing numbers last and remaining ties in the order the tracks were created.

A release in M1 is what the interface calls an album. Release groups, which gather editions of one album, and recordings, which tie the same performance across releases, are not derived from tags; they arrive with reconciliation (Q-04).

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
