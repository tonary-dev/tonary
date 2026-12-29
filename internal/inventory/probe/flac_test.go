package probe

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestQuickInvalidStreamInfo(t *testing.T) {
	for _, test := range []struct {
		name  string
		first metadataBlock
		code  string
	}{
		{"not first", metadataBlock{1, nil}, "streaminfo_missing"},
		{"wrong size", metadataBlock{streamInfoBlock, make([]byte, 33)}, "streaminfo_length"},
		{"zero sample rate", metadataBlock{streamInfoBlock, streamInfo(0, 16, 2, 1000)}, "streaminfo_properties"},
		{"low bit depth", metadataBlock{streamInfoBlock, streamInfo(44100, 3, 2, 1000)}, "streaminfo_properties"},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := quickBytes(t, flacFile(test.first,
				metadataBlock{streamInfoBlock, streamInfo(44100, 16, 2, 1000)},
				metadataBlock{commentBlock, comments("TITLE=Readable")},
			))
			if result.SampleRate != 0 || result.BitDepth != 0 || result.Channels != 0 || result.TotalSamples != 0 {
				t.Errorf("properties from invalid or later STREAMINFO: %+v", result)
			}
			if !slices.Equal(result.Tags, []Tag{{"TITLE", "Readable", false}}) {
				t.Errorf("tags after invalid STREAMINFO: %+v", result.Tags)
			}
			checkCodes(t, result, test.code)
		})
	}
}

func TestQuickDamagedBlocks(t *testing.T) {
	stream := metadataBlock{streamInfoBlock, streamInfo(44100, 16, 2, 1000)}
	want := []Tag{{"A", "first", false}, {"Z", "later block", false}}
	last := metadataBlock{commentBlock, comments("Z=later block")}
	brokenComment := comments("A=first", "B=truncated")
	partialBlock := flacFile(stream, metadataBlock{commentBlock, brokenComment})
	partialBlock = partialBlock[:len(partialBlock)-4]
	for _, test := range []struct {
		name  string
		data  []byte
		tags  []Tag
		codes []string
	}{
		{
			"block partially available", partialBlock,
			want[:1], []string{"block_truncated", "comment_length"},
		},
		{
			"comment overruns its block", flacFile(stream, metadataBlock{commentBlock, brokenComment[:len(brokenComment)-4]}, last),
			want, []string{"comment_length", "comments_repeated"},
		},
		{
			"fewer comments than declared", flacFile(stream, metadataBlock{commentBlock, brokenComment[:len(comments("A=first"))]}, last),
			want, []string{"comment_count_mismatch", "comments_repeated"},
		},
		{
			"extra comment bytes", flacFile(stream, metadataBlock{commentBlock, append(comments("A=first"), 1)}, last),
			want, []string{"comment_count_mismatch", "comments_repeated"},
		},
		{
			"invalid block type", flacFile(stream, metadataBlock{invalidBlock, nil}, last),
			nil, []string{"block_type_invalid"},
		},
		{
			"reserved block type", flacFile(stream, metadataBlock{126, []byte("reserved")}, last),
			want[1:], nil,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := quickBytes(t, test.data)
			if result.SampleRate != 44100 || result.TotalSamples != 1000 || !slices.Equal(result.Tags, test.tags) {
				t.Errorf("probe = %+v, want intact properties and tags %+v", result, test.tags)
			}
			checkCodes(t, result, test.codes...)
		})
	}
}

func TestQuickHugeDeclarations(t *testing.T) {
	for _, test := range hugeDeclarations() {
		t.Run(test.code, func(t *testing.T) {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			result := quickBytes(t, test.data)
			runtime.ReadMemStats(&after)
			if allocated := after.TotalAlloc - before.TotalAlloc; allocated >= 1<<20 {
				t.Errorf("allocated %d bytes for a %d-byte file", allocated, len(test.data))
			}
			checkCodes(t, result, test.code)
			if len(result.Pictures) != 0 || len(result.Diagnostics) != 1 {
				t.Fatalf("unexpected result: %+v", result)
			}
			if got := result.Diagnostics[0]; got.Declared != test.declared || got.Offset < 4 || got.Offset >= int64(len(test.data)) {
				t.Errorf("diagnostic = %+v, want declared length or count %d at its file offset", got, test.declared)
			}
		})
	}
}

type declarationCase struct {
	code     string
	data     []byte
	declared int64
}

func hugeDeclarations() []declarationCase {
	stream := metadataBlock{streamInfoBlock, streamInfo(44100, 16, 2, 1000)}
	largeBlock := flacFile(stream, metadataBlock{1, nil})
	copy(largeBlock[len(largeBlock)-3:], []byte{0xff, 0xff, 0xff})
	cases := []declarationCase{{"block_truncated", largeBlock, 0xffffff}}
	for _, test := range []struct {
		code   string
		kind   byte
		data   []byte
		offset int
		order  binary.ByteOrder
	}{
		{"comment_vendor_length", commentBlock, comments(), 0, binary.LittleEndian},
		{"comment_count_mismatch", commentBlock, comments("A=retained"), 4 + len(testVendor), binary.LittleEndian},
		{"comment_length", commentBlock, comments("A=lost"), 8 + len(testVendor), binary.LittleEndian},
		{"picture_media_type_length", pictureBlock, pictureBlockData("", "", nil), 4, binary.BigEndian},
		{"picture_description_length", pictureBlock, pictureBlockData("", "", nil), 8, binary.BigEndian},
		{"picture_data_length", pictureBlock, pictureBlockData("", "", nil), 28, binary.BigEndian},
	} {
		test.order.PutUint32(test.data[test.offset:], math.MaxUint32)
		cases = append(cases, declarationCase{test.code, flacFile(stream, metadataBlock{test.kind, test.data}), math.MaxUint32})
	}
	return cases
}

func TestQuickSkipsOversizedElements(t *testing.T) {
	stream := metadataBlock{streamInfoBlock, streamInfo(44100, 16, 2, 1000)}
	oversizedPicture := pictureBlockData("", "", nil)
	binary.BigEndian.PutUint32(oversizedPicture[28:], math.MaxUint32)
	oversizedMediaType := pictureBlockData(strings.Repeat("x", maxMediaTypeBytes+1), "", nil)
	result := quickBytes(t, flacFile(stream,
		metadataBlock{pictureBlock, oversizedPicture}, metadataBlock{pictureBlock, oversizedMediaType},
		metadataBlock{commentBlock, comments("A=before", strings.Repeat("X", maxCommentBytes+1), "Z=after")},
	))
	want := []Tag{{"A", "before", false}, {"Z", "after", false}}
	if result.SampleRate != 44100 || !slices.Equal(result.Tags, want) || len(result.Pictures) != 0 {
		t.Errorf("probe = %+v, want intact properties and tags %+v", result, want)
	}
	checkCodes(t, result, "picture_data_length", "picture_media_type_length", "comment_text_limit")
}

func TestQuickLimits(t *testing.T) {
	stream := metadataBlock{streamInfoBlock, streamInfo(44100, 16, 2, 1000)}
	t.Run("retained text", func(t *testing.T) {
		full := "X=" + strings.Repeat("x", maxCommentBytes-2)
		result := quickBytes(t, flacFile(stream, metadataBlock{commentBlock, comments(
			full, full, full, full[:len(full)-16], "X=seventeen bytes", "Z=sixteen bytes!", "X",
		)}))
		if len(result.Tags) != 5 || result.Tags[4] != (Tag{"Z", "sixteen bytes!", false}) {
			t.Errorf("retained %d tags, want four large tags followed by Z", len(result.Tags))
		}
		checkCodes(t, result, "comment_text_limit", "comment_text_limit")
	})
	t.Run("visited comments across blocks", func(t *testing.T) {
		values := make([]string, maxComments-1)
		values[0] = strings.Repeat("X", maxCommentBytes+1)
		for i := 1; i < len(values); i++ {
			values[i] = "X=small"
		}
		result := quickBytes(t, flacFile(stream,
			metadataBlock{commentBlock, comments(values...)},
			metadataBlock{commentBlock, comments("Z=last allowed", "Z=over limit")},
		))
		if len(result.Tags) != maxComments-1 || result.Tags[maxComments-2].Value != "last allowed" {
			t.Errorf("retained %d tags, want %d including the first tag in the repeated block", len(result.Tags), maxComments-1)
		}
		checkCodes(t, result, "comment_text_limit", "comments_repeated", "comment_count_limit")
	})
	t.Run("pictures", func(t *testing.T) {
		blocks := []metadataBlock{stream}
		for i := range maxPictures + 1 {
			blocks = append(blocks, metadataBlock{pictureBlock, pictureBlockData("image/png", "", []byte{byte(i)})})
		}
		blocks = append(blocks, metadataBlock{commentBlock, comments("Z=after pictures")})
		result := quickBytes(t, flacFile(blocks...))
		if len(result.Pictures) != maxPictures || len(result.Tags) != 1 {
			t.Errorf("got %d pictures and %d tags, want %d pictures and one tag", len(result.Pictures), len(result.Tags), maxPictures)
		}
		checkCodes(t, result, "picture_count_limit")
	})
	t.Run("metadata blocks", func(t *testing.T) {
		blocks := []metadataBlock{stream}
		for range maxMetadataBlocks - 2 {
			blocks = append(blocks, metadataBlock{1, nil})
		}
		blocks = append(blocks, metadataBlock{commentBlock, comments("Z=last allowed")})
		checkCodes(t, quickBytes(t, flacFile(blocks...)))
		blocks = append(blocks, metadataBlock{commentBlock, comments("Z=over limit")})
		result := quickBytes(t, flacFile(blocks...))
		if !slices.Equal(result.Tags, []Tag{{"Z", "last allowed", false}}) {
			t.Errorf("tags = %+v, want the tag from block %d", result.Tags, maxMetadataBlocks)
		}
		checkCodes(t, result, "block_limit")
	})
	t.Run("diagnostics", func(t *testing.T) {
		values := make([]string, maxDiagnostics+2)
		for i := range values {
			values[i] = "bare"
		}
		exact := quickBytes(t, flacFile(stream, metadataBlock{commentBlock, comments(values[:maxDiagnostics]...)}))
		over := quickBytes(t, flacFile(stream, metadataBlock{commentBlock, comments(values...)}))
		if len(exact.Diagnostics) != maxDiagnostics || len(over.Diagnostics) != maxDiagnostics || len(over.Tags) != len(values) {
			t.Fatal("diagnostics or retained tags did not respect their independent limits")
		}
		final := maxDiagnostics - 1
		if exact.Diagnostics[final].Code != "comment_missing_separator" || over.Diagnostics[final].Code != "diagnostics_omitted" ||
			!slices.Equal(exact.Diagnostics[:final], over.Diagnostics[:final]) {
			t.Errorf("last diagnostics at and over limit: %+v, %+v", exact.Diagnostics[final], over.Diagnostics[final])
		}
	})
}

func FuzzQuick(f *testing.F) {
	image := pictureBlockData("image/png", "test", []byte{1, 2, 3})
	sample := flacFile(metadataBlock{streamInfoBlock, streamInfo(44100, 16, 2, 1000)},
		metadataBlock{commentBlock, comments("A=first", "BARE", "COMMENT=caf\xe9", "A=second")}, metadataBlock{pictureBlock, image})
	for end := range len(sample) + 1 {
		f.Add(sample[:end])
	}
	f.Add(fileWithLargePicture())
	for _, test := range hugeDeclarations() {
		f.Add(test.data)
	}
	random := rand.New(rand.NewPCG(3, 9))
	for range 8 {
		data := make([]byte, random.IntN(100))
		for i := range data {
			data[i] = byte(random.Uint32())
		}
		f.Add(data)
		f.Add(append([]byte("fLaC"), data...))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		result := quickBytes(t, data)
		if result.ParserVersion != ParserVersion || len(result.Tags) > maxComments ||
			len(result.Pictures) > maxPictures || len(result.Diagnostics) > maxDiagnostics {
			t.Fatal("probe violated result bounds or version contract")
		}
		if (result.Format == FormatFLAC) != bytes.HasPrefix(data, []byte("fLaC")) {
			t.Fatal("format does not match file signature")
		}
		text := 0
		for _, tag := range result.Tags {
			length := len(tag.Name) + len(tag.Value)
			if length > maxCommentBytes {
				t.Fatal("probe retained an oversized tag")
			}
			text += length
		}
		if text > maxCommentText {
			t.Fatal("probe retained too much tag text")
		}
		for _, picture := range result.Pictures {
			if len(picture.MediaType) > maxMediaTypeBytes || picture.ByteLength > 0xffffff {
				t.Fatal("probe retained an oversized picture descriptor")
			}
			digest := sha256.New()
			n, err := io.Copy(digest, picture.Open(t.Context(), bytes.NewReader(data)))
			if err != nil || n != picture.ByteLength || !bytes.Equal(digest.Sum(nil), picture.SHA256[:]) {
				t.Fatalf("picture payload = %d bytes, %v, does not match its descriptor", n, err)
			}
		}
	})
}
