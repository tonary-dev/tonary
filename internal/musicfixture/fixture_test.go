package musicfixture

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	otherDir := t.TempDir()
	files := Generate(t, dir)
	if other := Generate(t, otherDir); !reflect.DeepEqual(files, other) {
		t.Fatal("Generate returned different manifests")
	}
	if !reflect.DeepEqual(files, Manifest()) {
		t.Fatal("Generate returned a different description from Manifest")
	}

	wantPaths := make([]string, 0, len(files))
	for _, f := range files {
		wantPaths = append(wantPaths, f.Path)
	}
	slices.Sort(wantPaths)
	for _, root := range []string{dir, otherDir} {
		if got := fixturePaths(t, root); !slices.Equal(got, wantPaths) {
			t.Fatalf("paths in %s = %q, want %q", root, got, wantPaths)
		}
	}

	firstRecording := ""
	md5sByID := make(map[int]string)
	idsByMD5 := make(map[string]int)
	for _, f := range files {
		t.Run(f.Path, func(t *testing.T) {
			fullPath := filepath.Join(dir, f.Path)
			data := readFile(t, fullPath)
			if !bytes.Equal(data, readFile(t, filepath.Join(otherDir, f.Path))) {
				t.Error("two independent generations produced different bytes")
			}
			if f.DuplicateOf != "" && !bytes.Equal(data, readFile(t, filepath.Join(dir, f.DuplicateOf))) {
				t.Errorf("bytes differ from duplicate source %q", f.DuplicateOf)
			}
			if f.Case == CaseSameRecording {
				if firstRecording != "" && bytes.Equal(data, readFile(t, firstRecording)) {
					t.Error("files containing the same recording should have different bytes")
				}
				firstRecording = fullPath
			}
			if f.Damage == DamageCorrupt {
				rejectsFile(t, "flac", "-t", fullPath)
				rejectsFile(t, "metaflac", "--show-sample-rate", fullPath)
				return
			}
			if f.Codec != "flac" {
				checkLossy(t, fullPath, f)
				return
			}

			md5 := checkFLAC(t, dir, f)
			if prior, ok := md5sByID[f.AudioID]; ok && prior != md5 {
				t.Errorf("audio ID %d has two STREAMINFO MD5s: %s and %s", f.AudioID, prior, md5)
			}
			if prior, ok := idsByMD5[md5]; ok && prior != f.AudioID {
				t.Errorf("STREAMINFO MD5 %s belongs to distinct audio IDs %d and %d", md5, prior, f.AudioID)
			}
			md5sByID[f.AudioID] = md5
			idsByMD5[md5] = f.AudioID
		})
	}
}

func TestManifestCases(t *testing.T) {
	byCase := make(map[Case][]File)
	for _, f := range Manifest() {
		if f.Path == "" || f.Meaning == "" {
			t.Errorf("fixture is missing its path or meaning: %+v", f)
		}
		byCase[f.Case] = append(byCase[f.Case], f)
	}
	counts := map[Case]int{
		CaseFormats: 4, CaseSameRecording: 2, CaseEditions: 5, CaseMultiDisc: 4,
		CaseCredits: 5, CaseConflictingTags: 3, CaseDuplicate: 1, CaseMalformedTags: 1,
		CaseTruncated: 1, CaseCorrupt: 1,
	}
	if len(byCase) != len(counts) {
		t.Fatalf("got %d cases, want %d", len(byCase), len(counts))
	}
	for c, count := range counts {
		if got := len(byCase[c]); got != count {
			t.Fatalf("%s has %d files, want %d", c, got, count)
		}
	}

	formats := byCase[CaseFormats]
	for i, codec := range []string{"flac", "mp3", "aac", "vorbis"} {
		f := formats[i]
		if f.Codec != codec || f.Release != formats[0].Release || f.Position != i+1 {
			t.Errorf("unexpected format or release position for %s", f.Path)
		}
		var wantCover []byte
		if i < 3 {
			wantCover = formats[0].Artwork
		}
		if !bytes.Equal(f.Artwork, wantCover) || (i < 3 && len(f.Artwork) == 0) {
			t.Errorf("unexpected cover for %s", f.Path)
		}
	}

	shared := byCase[CaseSameRecording]
	if shared[0].Recording != shared[1].Recording || shared[0].AudioID != shared[1].AudioID ||
		shared[0].Release == shared[1].Release || shared[0].Position == shared[1].Position ||
		tagValue(shared[1], "ALBUMARTIST") != "Various Artists" ||
		!slices.Equal(shared[0].CreditedArtists, shared[1].CreditedArtists) {
		t.Error("expected matching recording, audio and credits on different releases and positions")
	}

	editions := byCase[CaseEditions]
	for i, f := range editions {
		edition := editions[0]
		if i >= 2 {
			edition = editions[2]
		}
		if f.Release != edition.Release || f.SampleRate != edition.SampleRate || f.BitDepth != edition.BitDepth ||
			tagValue(f, "DATE") != tagValue(edition, "DATE") ||
			tagValue(f, "ALBUM") != tagValue(editions[0], "ALBUM") ||
			tagValue(f, "ALBUMARTIST") != tagValue(editions[0], "ALBUMARTIST") {
			t.Errorf("inconsistent edition description for %s", f.Path)
		}
	}
	original, remaster, bonus := editions[0], editions[2], editions[4]
	if original.Release == remaster.Release || tagValue(original, "DATE") == tagValue(remaster, "DATE") ||
		original.BitDepth != 16 || original.SampleRate != 44100 || remaster.BitDepth != 24 || remaster.SampleRate != 96000 {
		t.Error("expected distinct editions and dates with 16-bit/44.1 kHz and 24-bit/96 kHz audio")
	}
	for i := range 2 {
		if editions[i].Recording != editions[i+2].Recording || editions[i].AudioID == editions[i+2].AudioID ||
			bonus.Recording == editions[i].Recording {
			t.Error("expected two remastered recordings and a remaster-only bonus recording")
		}
	}

	discs := byCase[CaseMultiDisc]
	for i, f := range discs {
		parent := filepath.Base(filepath.Dir(f.Path))
		if f.Release != discs[0].Release || f.Disc != i/2+1 || f.Position != i%2+1 ||
			parent != "Disc "+strconv.Itoa(f.Disc) || tagValue(f, "ALBUMARTIST") != "Måneflod" {
			t.Errorf("unexpected multi-disc numbering or artist for %s", f.Path)
		}
	}

	credits := byCase[CaseCredits]
	for i, artist := range []string{"Salt & Cedar", "Juno, Vale and the Tide", "Hollis feat. The Weather"} {
		if !slices.Equal(credits[i].CreditedArtists, []string{artist}) || tagValue(credits[i], "ARTIST") != artist {
			t.Errorf("%s should credit a single artist named %q", credits[i].Path, artist)
		}
	}
	if !slices.Equal(credits[3].CreditedArtists, []string{"Lumen Finch", "Reed Dial"}) ||
		tagValue(credits[3], "ARTIST") != "Lumen Finch & Reed Dial" ||
		tagCount(credits[3], "ARTISTS") != 2 ||
		!slices.Equal(credits[3].Tags[len(credits[3].Tags)-2:], []Tag{{"ARTISTS", "Lumen Finch"}, {"ARTISTS", "Reed Dial"}}) {
		t.Error("expected the ampersand collaboration to carry both structured credits")
	}
	if !slices.Equal(credits[4].CreditedArtists, []string{"Iris Spool", "Slate Hour"}) ||
		tagValue(credits[4], "ARTIST") != "Iris Spool feat. Slate Hour" ||
		tagCount(credits[4], "ARTISTS") != 0 {
		t.Error("expected the featured collaboration to carry only the literal artist tag")
	}

	conflicts := byCase[CaseConflictingTags]
	base, spelling, artist := conflicts[0], conflicts[1], conflicts[2]
	if base.Release != spelling.Release || base.Release != artist.Release ||
		tagValue(base, "ALBUM") == tagValue(spelling, "ALBUM") ||
		tagValue(base, "DATE") == tagValue(spelling, "DATE") ||
		tagValue(base, "ALBUMARTIST") == tagValue(artist, "ALBUMARTIST") {
		t.Error("expected conflicting album spelling, date and album artist on one release")
	}

	duplicate := byCase[CaseDuplicate][0]
	if duplicate.DuplicateOf != formats[0].Path || duplicate.AudioID != formats[0].AudioID ||
		duplicate.Recording != formats[0].Recording || duplicate.Release != formats[0].Release ||
		filepath.Dir(duplicate.Path) == filepath.Dir(formats[0].Path) {
		t.Error("expected the formats FLAC at an unrelated path with the same identities")
	}

	malformed := byCase[CaseMalformedTags][0]
	raw := tagValue(malformed, "")
	latin1 := tagValue(malformed, "COMMENT")
	if malformed.Damage != DamageMalformedTags || raw == "" || strings.Contains(raw, "=") || utf8.ValidString(latin1) {
		t.Error("expected one comment without an equals sign and one invalid UTF-8 value")
	}
	truncated, corrupt := byCase[CaseTruncated][0], byCase[CaseCorrupt][0]
	if truncated.Damage != DamageTruncated || truncated.Codec != "flac" || truncated.SourceSamples == 0 || len(truncated.Tags) == 0 {
		t.Error("expected the truncated FLAC manifest to describe its intact header")
	}
	if corrupt.Damage != DamageCorrupt || corrupt.Codec != "" || corrupt.SampleRate != 0 || corrupt.Channels != 0 ||
		corrupt.BitDepth != 0 || corrupt.SourceSamples != 0 || len(corrupt.Tags) != 0 || len(corrupt.Artwork) != 0 {
		t.Error("expected the corrupt fixture to have no readable metadata")
	}
}

func TestWriteFixturePreservesExistingFile(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	const name = "existing.flac"
	if err := writeFixture(root, name, []byte("existing file")); err != nil {
		t.Fatal(err)
	}
	if err := writeFixture(root, name, []byte("new fixture")); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("writeFixture returned %v, want a file-exists error", err)
	}
	got, err := root.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "existing file" {
		t.Errorf("existing content was modified: %q", got)
	}
}

func checkFLAC(t *testing.T, dir string, f File) string {
	t.Helper()
	fullPath := filepath.Join(dir, f.Path)
	info := toolOutput(t, "metaflac", "--no-utf8-convert", "--show-sample-rate", "--show-bps", "--show-channels", "--show-total-samples", "--show-md5sum", fullPath)
	fields := strings.Fields(string(info))
	want := []string{
		strconv.Itoa(f.SampleRate), strconv.Itoa(f.BitDepth),
		strconv.Itoa(f.Channels), strconv.Itoa(f.SourceSamples),
	}
	if len(fields) != len(want)+1 || !slices.Equal(fields[:len(want)], want) {
		t.Fatalf("STREAMINFO = %q, want %q followed by MD5", fields, want)
	}

	comments := toolOutput(t, "metaflac", "--no-utf8-convert", "--export-tags-to=-", fullPath)
	var wantComments strings.Builder
	for _, tag := range f.Tags {
		wantComments.WriteString(tag.comment())
		wantComments.WriteByte('\n')
	}
	if string(comments) != wantComments.String() {
		t.Errorf("comments = %q, want %q", comments, wantComments.String())
	}
	if len(f.Artwork) > 0 {
		got := toolOutput(t, "metaflac", "--no-utf8-convert", "--export-picture-to=-", fullPath)
		if !bytes.Equal(got, f.Artwork) {
			t.Error("embedded picture bytes differ from manifest")
		}
	} else if got := toolOutput(t, "metaflac", "--no-utf8-convert", "--list", "--block-type=PICTURE", fullPath); len(got) > 0 {
		t.Error("unexpected embedded picture")
	}
	if f.Damage == DamageTruncated {
		rejectsFile(t, "flac", "-t", fullPath)
	} else {
		toolOutput(t, "flac", "-t", fullPath)
	}
	return fields[len(want)]
}

func checkLossy(t *testing.T, fullPath string, f File) {
	t.Helper()
	type stream struct {
		Codec       string            `json:"codec_name"`
		Kind        string            `json:"codec_type"`
		SampleRate  string            `json:"sample_rate"`
		Channels    int               `json:"channels"`
		Duration    string            `json:"duration"`
		Tags        map[string]string `json:"tags"`
		Disposition struct {
			Picture int `json:"attached_pic"`
		} `json:"disposition"`
	}
	var probe struct {
		Streams []stream `json:"streams"`
		Format  struct {
			Tags map[string]string `json:"tags"`
		} `json:"format"`
	}
	out := toolOutput(t, "ffprobe", "-v", "error", "-show_streams", "-show_format", "-of", "json", fullPath)
	if err := json.Unmarshal(out, &probe); err != nil {
		t.Fatalf("decode ffprobe output: %v", err)
	}

	var audio []stream
	pictures := 0
	for _, s := range probe.Streams {
		switch {
		case s.Kind == "audio":
			audio = append(audio, s)
		case s.Kind == "video" && s.Disposition.Picture == 1:
			pictures++
		default:
			t.Errorf("unexpected %q stream with codec %q", s.Kind, s.Codec)
		}
	}
	wantPictures := 0
	if len(f.Artwork) > 0 {
		wantPictures = 1
	}
	if pictures != wantPictures {
		t.Errorf("attached pictures = %d, want %d", pictures, wantPictures)
	}
	if len(audio) != 1 {
		t.Fatalf("audio streams = %d, want one", len(audio))
	}
	s := audio[0]
	if s.Codec != f.Codec || s.SampleRate != strconv.Itoa(f.SampleRate) || s.Channels != f.Channels {
		t.Errorf("audio = %s, %s Hz, %d channels, want %s, %d Hz, %d channels",
			s.Codec, s.SampleRate, s.Channels, f.Codec, f.SampleRate, f.Channels)
	}
	wantDuration := float64(f.SourceSamples) / float64(f.SampleRate)
	if got, err := strconv.ParseFloat(s.Duration, 64); err != nil || math.Abs(got-wantDuration) > 0.1 {
		t.Errorf("duration = %q seconds, want %.3f ± 0.100", s.Duration, wantDuration)
	}

	tags := probe.Format.Tags
	if f.Codec == "vorbis" {
		tags = s.Tags
	}
	normalized := make(map[string]string, len(tags))
	for key, value := range tags {
		normalized[strings.ToLower(key)] = value
	}
	for _, tag := range f.Tags {
		if got := normalized[ffmpegTagKey(tag.Name)]; got != tag.Value {
			t.Errorf("tag %s = %q, want %q (ffprobe tags %v)", tag.Name, got, tag.Value, tags)
		}
	}
}

func tagValue(f File, name string) string {
	for _, tag := range f.Tags {
		if tag.Name == name {
			return tag.Value
		}
	}
	return ""
}

func tagCount(f File, name string) int {
	count := 0
	for _, tag := range f.Tags {
		if tag.Name == name {
			count++
		}
	}
	return count
}

func fixturePaths(t *testing.T, dir string) []string {
	t.Helper()
	var paths []string
	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			paths = append(paths, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(paths)
	return paths
}

func readFile(t *testing.T, fullPath string) []byte {
	t.Helper()
	data, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func toolOutput(t *testing.T, tool string, args ...string) []byte {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), tool, args...).Output()
	if err != nil {
		var failure *exec.ExitError
		if errors.As(err, &failure) {
			t.Fatalf("%s %q: %v\n%s", tool, args, err, failure.Stderr)
		}
		t.Fatalf("%s %q: %v", tool, args, err)
	}
	return out
}

func rejectsFile(t *testing.T, tool string, args ...string) {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), tool, args...).CombinedOutput()
	var failure *exec.ExitError
	if !errors.As(err, &failure) {
		t.Errorf("%s %q: expected a nonzero exit, got %v\n%s", tool, args, err, out)
	}
}
