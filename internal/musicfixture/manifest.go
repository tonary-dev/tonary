// Package musicfixture generates a small synthetic library for Go tests.
// Files are byte-identical across runs in one development shell on one
// architecture. Lossy encoder output can differ between architectures.
package musicfixture

import (
	"cmp"
	"path"
	"slices"
	"strconv"
)

// Case identifies the library scenario a file belongs to.
type Case string

const (
	CaseFormats         Case = "formats"
	CaseSameRecording   Case = "same-recording"
	CaseEditions        Case = "editions"
	CaseMultiDisc       Case = "multi-disc"
	CaseCredits         Case = "credits"
	CaseConflictingTags Case = "conflicting-tags"
	CaseDuplicate       Case = "duplicate"
	CaseMalformedTags   Case = "malformed-tags"
	CaseTruncated       Case = "truncated"
	CaseCorrupt         Case = "corrupt"
)

// Damage identifies an intentional defect in a fixture.
type Damage string

const (
	DamageNone          Damage = ""
	DamageMalformedTags Damage = "malformed-tags"
	DamageTruncated     Damage = "truncated"
	DamageCorrupt       Damage = "corrupt"
)

// Tag uses Vorbis comment names in every format. An empty Name denotes a raw
// comment with no equals sign. Value can contain invalid UTF-8.
type Tag struct {
	Name  string
	Value string
}

func (tag Tag) comment() string {
	if tag.Name == "" {
		return tag.Value
	}
	return tag.Name + "=" + tag.Value
}

// File describes a fixture and the intended identities behind its evidence.
// Path uses slashes and is relative to the generated root. BitDepth is zero for
// lossy files, and SourceSamples counts PCM samples per channel before encoding
// or truncation. Tags are in authored order, including repeats. Encoder-added
// non-FLAC tags are omitted.
//
// Release and Recording are fixture-local IDs. Equal nonzero AudioIDs have
// identical source PCM. An AudioID of zero denotes absent audio.
type File struct {
	Path    string
	Case    Case
	Meaning string

	Codec         string
	SampleRate    int
	Channels      int
	BitDepth      int
	SourceSamples int
	Tags          []Tag
	Artwork       []byte

	Release         string
	Disc            int
	Position        int
	Recording       string
	CreditedArtists []string

	AudioID     int
	DuplicateOf string
	Damage      Damage
}

type release struct {
	caseName                     Case
	dir, id, album, artist, date string
	sampleRate, bitDepth         int
}

// A track can override its release's album, artist and date tags.
type track struct {
	path, title, meaning     string
	audioID                  int
	codec, recording         string
	disc, position           int
	artist                   string
	creditedArtists          []string
	album, albumArtist, date string
	extraTags                []Tag
	cover                    bool
	damage                   Damage
}

// Manifest describes every expected file without writing the library.
func Manifest() []File {
	var files []File
	cover := coverPNG()
	add := func(r release, tracks ...track) {
		for i, t := range tracks {
			files = append(files, r.file(t, i+1, cover))
		}
	}

	add(release{caseName: CaseFormats, dir: "Formats", id: "window-signals", album: "Window Signals", artist: "Copper Lanterns", date: "2021"},
		track{path: "01-blue-window.flac", title: "Blue Window", audioID: 1, cover: true, meaning: "The FLAC track has a PNG cover and a byte-identical copy elsewhere."},
		track{path: "02-paper-antenna.mp3", title: "Paper Antenna", audioID: 2, codec: "mp3", cover: true, meaning: "The MP3 track carries the release cover in its ID3 tag."},
		track{path: "03-lamp-code.m4a", title: "Lamp Code", audioID: 3, codec: "aac", cover: true, meaning: "The M4A track contains AAC audio and the embedded release cover."},
		track{path: "04-open-shutter.ogg", title: "Open Shutter", audioID: 4, codec: "vorbis", meaning: "The Ogg Vorbis track has text tags and no embedded cover."},
	)

	add(release{caseName: CaseSameRecording, dir: "Same Recording/Artist Album", id: "weather-glass", album: "Weather Glass", artist: "Glass Kestrels", date: "2017"},
		track{path: "02-still-current.flac", title: "Still Current", position: 2, audioID: 5, recording: "still-current", meaning: "The artist album has the original occurrence of the shared recording."},
	)
	add(release{caseName: CaseSameRecording, dir: "Same Recording/Compilation", id: "quiet-beacons", album: "Quiet Beacons", artist: "Various Artists", date: "2022"},
		track{path: "07-still-current.flac", title: "Still Current", position: 7, audioID: 5, recording: "still-current", artist: "Glass Kestrels", meaning: "The compilation has the same recording and PCM at a different position with different album tags."},
	)

	add(release{caseName: CaseEditions, dir: "Editions/Tidal Ink (Original)", id: "tidal-ink-original", album: "Tidal Ink", artist: "Morrow Cartographers", date: "2009"},
		track{path: "01-low-water.flac", title: "Low Water", audioID: 6, recording: "tidal-ink-low-water", meaning: "The original edition contains the earlier master of Low Water."},
		track{path: "02-ink-line.flac", title: "Ink Line", audioID: 7, recording: "tidal-ink-ink-line", meaning: "The original edition contains the earlier master of Ink Line."},
	)
	add(release{caseName: CaseEditions, dir: "Editions/Tidal Ink (Remaster)", id: "tidal-ink-remaster", album: "Tidal Ink", artist: "Morrow Cartographers", date: "2024", sampleRate: 96000, bitDepth: 24},
		track{path: "01-low-water.flac", title: "Low Water", audioID: 8, recording: "tidal-ink-low-water", meaning: "The remaster retains the Low Water recording identity with different PCM."},
		track{path: "02-ink-line.flac", title: "Ink Line", audioID: 9, recording: "tidal-ink-ink-line", meaning: "The remaster retains the Ink Line recording identity with different PCM."},
		track{path: "03-dry-dock.flac", title: "Dry Dock", audioID: 10, meaning: "Dry Dock is a bonus recording found only on the remaster."},
	)

	add(release{caseName: CaseMultiDisc, dir: "Multi Disc", id: "night-ferry-atlas", album: "Night Ferry Atlas", artist: "Måneflod", date: "2019"},
		track{path: "Disc 1/01-beacon.flac", title: "Beacon", audioID: 11, meaning: "The first disc starts at track one and carries a non-ASCII album artist."},
		track{path: "Disc 1/02-crossing.flac", title: "Crossing", audioID: 12, meaning: "Crossing follows Beacon on the first disc."},
		track{path: "Disc 2/01-watermark.flac", title: "Watermark", disc: 2, position: 1, audioID: 13, meaning: "Track numbering restarts at one on the second disc."},
		track{path: "Disc 2/02-landing.flac", title: "Landing", disc: 2, position: 2, audioID: 14, meaning: "Landing follows Watermark on the second disc of the same release."},
	)

	add(release{caseName: CaseCredits, dir: "Credits", id: "borrowed-compass", album: "Borrowed Compass", artist: "Various Artists", date: "2020"},
		track{path: "01-grain.flac", title: "Grain", audioID: 15, artist: "Salt & Cedar", meaning: "Salt & Cedar is a single artist with an ampersand in its name."},
		track{path: "02-tidemark.flac", title: "Tidemark", audioID: 16, artist: "Juno, Vale and the Tide", meaning: "Juno, Vale and the Tide is a single artist with a comma in its name."},
		track{path: "03-front.flac", title: "Front", audioID: 17, artist: "Hollis feat. The Weather", meaning: "Hollis feat. The Weather is a single artist with feat. in its name."},
		track{path: "04-splice.flac", title: "Splice", audioID: 18, artist: "Lumen Finch & Reed Dial", creditedArtists: []string{"Lumen Finch", "Reed Dial"}, extraTags: []Tag{{"ARTISTS", "Lumen Finch"}, {"ARTISTS", "Reed Dial"}}, meaning: "The ampersand credit is a collaboration with two repeated ARTISTS comments."},
		track{path: "05-weather-vane.flac", title: "Weather Vane", audioID: 19, artist: "Iris Spool feat. Slate Hour", creditedArtists: []string{"Iris Spool", "Slate Hour"}, meaning: "The featured credit is a collaboration with only the literal ARTIST comment."},
	)

	add(release{caseName: CaseConflictingTags, dir: "Conflicting Tags", id: "semaphore-garden", album: "Semaphore Garden", artist: "Field Loom", date: "2018"},
		track{path: "01-petal.flac", title: "Petal", audioID: 20, meaning: "Petal has the intended album spelling, date and album artist."},
		track{path: "02-flag.flac", title: "Flag", audioID: 21, album: "Semafore Garden", date: "2019", meaning: "Flag has a misspelled album tag and a conflicting date on the same release."},
		track{path: "03-hinge.flac", title: "Hinge", audioID: 22, albumArtist: "Field Loom Ensemble", meaning: "Hinge has a conflicting album artist tag on the same release."},
	)

	duplicate := files[0]
	duplicate.DuplicateOf = duplicate.Path
	duplicate.Path = "Unrelated Folder/Saved Copy.flac"
	duplicate.Case = CaseDuplicate
	duplicate.Meaning = "This unrelated path holds an exact byte copy of the formats FLAC track."
	duplicate.Tags = slices.Clone(duplicate.Tags)
	duplicate.Artwork = slices.Clone(duplicate.Artwork)
	duplicate.CreditedArtists = slices.Clone(duplicate.CreditedArtists)
	files = append(files, duplicate)

	add(release{caseName: CaseMalformedTags, dir: "Damage", id: "unlatched", album: "Unlatched", artist: "Marsh Relay", date: "2023"},
		track{path: "malformed-tags.flac", title: "Loose Latch", audioID: 23, damage: DamageMalformedTags, extraTags: []Tag{{"", "X:missing-equals"}, {"COMMENT", "Sealed caf\xe9"}}, meaning: "The audio is valid, with one comment missing its equals sign and one containing a Latin-1 byte."},
	)
	add(release{caseName: CaseTruncated, dir: "Damage", id: "broken-span", album: "Broken Span", artist: "Reservoir Loom", date: "2023"},
		track{path: "truncated.flac", title: "Broken Span", audioID: 24, damage: DamageTruncated, meaning: "The intact FLAC header describes a track whose audio ends partway through."},
	)
	return append(files, File{
		Path:    "Damage/corrupt.flac",
		Case:    CaseCorrupt,
		Damage:  DamageCorrupt,
		Meaning: "This zero-filled file has a FLAC extension and no readable header.",
	})
}

func (r release) file(t track, position int, cover []byte) File {
	f := File{
		Path:       path.Join(r.dir, t.path),
		Case:       r.caseName,
		Meaning:    t.meaning,
		Codec:      cmp.Or(t.codec, "flac"),
		SampleRate: cmp.Or(r.sampleRate, 44100),
		Channels:   2,
		Release:    r.id,
		Disc:       cmp.Or(t.disc, 1),
		Position:   cmp.Or(t.position, position),
		AudioID:    t.audioID,
		Damage:     t.damage,
	}
	if f.Codec == "flac" {
		f.BitDepth = cmp.Or(r.bitDepth, 16)
	}
	f.SourceSamples = f.SampleRate * (100 + 4*f.AudioID) / 100
	f.Recording = cmp.Or(t.recording, r.id+"/"+strconv.Itoa(f.Disc)+"-"+strconv.Itoa(f.Position))
	artist := cmp.Or(t.artist, r.artist)
	f.CreditedArtists = t.creditedArtists
	if len(f.CreditedArtists) == 0 {
		f.CreditedArtists = []string{artist}
	}
	f.Tags = append([]Tag{
		{"TITLE", t.title},
		{"ARTIST", artist},
		{"ALBUM", cmp.Or(t.album, r.album)},
		{"ALBUMARTIST", cmp.Or(t.albumArtist, r.artist)},
		{"DATE", cmp.Or(t.date, r.date)},
		{"DISCNUMBER", strconv.Itoa(f.Disc)},
		{"TRACKNUMBER", strconv.Itoa(f.Position)},
	}, t.extraTags...)
	if t.cover {
		f.Artwork = slices.Clone(cover)
	}
	return f
}
