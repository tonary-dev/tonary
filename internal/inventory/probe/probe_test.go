package probe

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"unicode/utf8"

	"github.com/tonary-dev/tonary/internal/musicfixture"
)

func TestQuickFixture(t *testing.T) {
	dir := t.TempDir()
	for _, fixture := range musicfixture.Generate(t, dir) {
		if filepath.Ext(fixture.Path) != ".flac" {
			continue
		}
		t.Run(fixture.Path, func(t *testing.T) {
			file, err := os.Open(filepath.Join(dir, fixture.Path))
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			info, err := file.Stat()
			if err != nil {
				t.Fatal(err)
			}
			result, err := Quick(t.Context(), file, info.Size())
			if err != nil {
				t.Fatal(err)
			}
			if fixture.Damage == musicfixture.DamageCorrupt {
				want := Result{Format: FormatUnknown, ParserVersion: ParserVersion}
				if !reflect.DeepEqual(result, want) {
					t.Fatalf("corrupt file = %+v, want %+v", result, want)
				}
				return
			}
			if result.Format != FormatFLAC || result.Codec != fixture.Codec || result.ParserVersion != ParserVersion ||
				result.SampleRate != fixture.SampleRate || result.Channels != fixture.Channels ||
				result.BitDepth != fixture.BitDepth || result.TotalSamples != uint64(fixture.SourceSamples) {
				t.Errorf("unexpected technical properties: %+v", result)
			}
			var tags []Tag
			for _, tag := range fixture.Tags {
				tags = append(tags, Tag{tag.Name, tag.Value, tag.Name == "" || !utf8.ValidString(tag.Value)})
			}
			if !slices.Equal(result.Tags, tags) {
				t.Errorf("tags = %+v, want %+v", result.Tags, tags)
			}
			if fixture.Damage == musicfixture.DamageMalformedTags {
				checkCodes(t, result, "comment_missing_separator", "comment_invalid_utf8")
			} else {
				checkCodes(t, result)
			}
			if len(fixture.Artwork) == 0 {
				if len(result.Pictures) != 0 {
					t.Errorf("unexpected pictures: %+v", result.Pictures)
				}
				return
			}
			if len(result.Pictures) != 1 {
				t.Fatalf("got %d pictures, want one cover", len(result.Pictures))
			}
			picture := result.Pictures[0]
			config, err := png.DecodeConfig(bytes.NewReader(fixture.Artwork))
			if err != nil {
				t.Fatal(err)
			}
			if picture.Type != 3 || picture.MediaType != "image/png" ||
				picture.Width != uint32(config.Width) || picture.Height != uint32(config.Height) {
				t.Errorf("unexpected cover descriptor: %+v", picture)
			}
			checkPicture(t, file, picture, fixture.Artwork)
		})
	}
}

func TestQuickPreservesOccurrences(t *testing.T) {
	result := quickBytes(t, flacFile(
		metadataBlock{streamInfoBlock, streamInfo(48000, 24, 6, 1<<35+17)},
		metadataBlock{commentBlock, comments("GENRE=Jazz", "x-UnKnOwN=a=b", "GENRE=Folk", "=value", "bare")},
		metadataBlock{commentBlock, comments("TITLE=Late")},
	))
	if result.SampleRate != 48000 || result.BitDepth != 24 || result.Channels != 6 || result.TotalSamples != 1<<35+17 {
		t.Errorf("unexpected technical properties: %+v", result)
	}
	want := []Tag{
		{"GENRE", "Jazz", false}, {"x-UnKnOwN", "a=b", false}, {"GENRE", "Folk", false},
		{"", "value", false}, {"", "bare", true}, {"TITLE", "Late", false},
	}
	if !slices.Equal(result.Tags, want) {
		t.Errorf("tags = %+v, want %+v", result.Tags, want)
	}
	checkCodes(t, result, "comment_missing_separator", "comments_repeated")
}

func TestQuickSkipsUnusedBytes(t *testing.T) {
	link := []byte("https://example.invalid/cover.png")
	stream := streamInfo(44100, 16, 2, 400)
	comment := comments("TITLE=Readable")
	padding := make([]byte, 50_000)
	description := "description"
	picture := pictureBlockData("-->", description, link)
	file := flacFile(
		metadataBlock{streamInfoBlock, stream}, metadataBlock{commentBlock, comment},
		metadataBlock{1, padding}, metadataBlock{pictureBlock, picture},
	)
	audioStart := int64(len(file))
	file = append(file, make([]byte, 1000)...)
	commentStart := int64(4 + 4 + len(stream) + 4)
	paddingStart := commentStart + int64(len(comment)+4)
	descriptionStart := paddingStart + int64(len(padding)+4+8+len("-->")+4)
	forbidden := [][2]int64{
		{commentStart + 4, commentStart + 4 + int64(len(testVendor))},
		{paddingStart, paddingStart + int64(len(padding))},
		{descriptionStart, descriptionStart + int64(len(description))},
		{audioStart, int64(len(file))},
	}
	reader := readerAtFunc(func(dst []byte, offset int64) (int, error) {
		for _, span := range forbidden {
			if offset < span[1] && offset+int64(len(dst)) > span[0] {
				t.Fatalf("read at byte %d for %d bytes intersects skipped span %v", offset, len(dst), span)
			}
		}
		return bytes.NewReader(file).ReadAt(dst, offset)
	})
	result, err := Quick(t.Context(), reader, int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	checkCodes(t, result)
	if len(result.Pictures) != 1 || result.Pictures[0].MediaType != "-->" {
		t.Fatalf("linked picture = %+v", result.Pictures)
	}
	checkPicture(t, reader, result.Pictures[0], link)
}

func TestQuickReadErrors(t *testing.T) {
	data := fileWithLargePicture()
	file := bytes.NewReader(data)
	var reads int
	countingReader := readerAtFunc(func(dst []byte, offset int64) (int, error) {
		reads++
		if len(dst) > readBufferSize {
			t.Errorf("read %d requested %d bytes", reads, len(dst))
		}
		return file.ReadAt(dst, offset)
	})
	result, err := Quick(t.Context(), countingReader, int64(len(data)))
	if err != nil || len(result.Pictures) != 1 || result.Pictures[0].ByteLength <= readBufferSize {
		t.Fatalf("large-picture probe = %+v, %v", result, err)
	}
	picture := result.Pictures[0]
	probeReads := reads
	reads = 0
	if _, err := io.Copy(io.Discard, picture.Open(t.Context(), countingReader)); err != nil {
		t.Fatal(err)
	}
	pictureReads := reads
	if pictureReads < 2 {
		t.Fatalf("picture was read in %d calls", pictureReads)
	}
	verifyProbe := func(ctx context.Context, reader io.ReaderAt) error {
		got, err := Quick(ctx, reader, int64(len(data)))
		if !reflect.DeepEqual(got, Result{}) {
			return errors.New("probe returned a nonzero result after a read failure")
		}
		return err
	}
	verifyPicture := func(ctx context.Context, reader io.ReaderAt) error {
		_, err := io.Copy(io.Discard, picture.Open(ctx, reader))
		return err
	}
	operations := []struct {
		name   string
		reads  int
		verify func(context.Context, io.ReaderAt) error
	}{
		{"Quick", probeReads, verifyProbe}, {"Open", pictureReads, verifyPicture},
	}

	storageError := errors.New("storage failure")
	for _, fault := range []struct {
		name   string
		cancel bool
		read   error
		want   error
	}{
		{"cancellation", true, nil, context.Canceled},
		{"storage error", false, storageError, storageError},
		{"cancellation during failed read", true, storageError, context.Canceled},
	} {
		for _, operation := range operations {
			for read := 1; read <= operation.reads; read++ {
				name := fault.name + "/" + operation.name + "/" + strconv.Itoa(read)
				t.Run(name, func(t *testing.T) {
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()
					calls := 0
					reader := readerAtFunc(func(dst []byte, offset int64) (int, error) {
						calls++
						if calls == read {
							if fault.cancel {
								cancel()
							}
							if fault.read != nil {
								return 0, fault.read
							}
						}
						return file.ReadAt(dst, offset)
					})
					err := operation.verify(ctx, reader)
					if !errors.Is(err, fault.want) || calls != read {
						t.Errorf("got %v after %d reads, want %v after %d reads", err, calls, fault.want, read)
					}
				})
			}
		}
	}

	short := bytes.NewReader(data[:len(data)-1])
	result, err = Quick(t.Context(), short, int64(len(data)))
	if !errors.Is(err, io.ErrUnexpectedEOF) || !reflect.DeepEqual(result, Result{}) {
		t.Errorf("probe using stale size = %+v, %v, want zero result and unexpected EOF", result, err)
	}
	if _, err := io.Copy(io.Discard, picture.Open(t.Context(), short)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("reading shortened picture = %v, want unexpected EOF", err)
	}
}

func TestQuickCanceledBeforeAnyReads(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	reader := readerAtFunc(func([]byte, int64) (int, error) {
		t.Fatal("read after cancellation")
		return 0, nil
	})
	for _, size := range []int64{0, 4} {
		result, err := Quick(ctx, reader, size)
		if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(result, Result{}) {
			t.Errorf("canceled probe at size %d = %+v, %v", size, result, err)
		}
	}
}

type readerAtFunc func([]byte, int64) (int, error)

func (f readerAtFunc) ReadAt(dst []byte, offset int64) (int, error) {
	return f(dst, offset)
}

func quickBytes(t *testing.T, data []byte) Result {
	t.Helper()
	result, err := Quick(t.Context(), bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func checkCodes(t *testing.T, result Result, want ...string) {
	t.Helper()
	var codes []string
	for _, diagnostic := range result.Diagnostics {
		codes = append(codes, diagnostic.Code)
	}
	if !slices.Equal(codes, want) {
		t.Errorf("diagnostics = %+v, want codes %q", result.Diagnostics, want)
	}
}

func checkPicture(t *testing.T, file io.ReaderAt, picture Picture, want []byte) {
	t.Helper()
	data, err := io.ReadAll(picture.Open(t.Context(), file))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, want) {
		t.Error("picture bytes differ from expected payload")
	}
	if int64(len(data)) != picture.ByteLength || sha256.Sum256(data) != picture.SHA256 {
		t.Errorf("picture payload does not match descriptor %+v", picture)
	}
}

type metadataBlock struct {
	kind byte
	data []byte
}

func flacFile(blocks ...metadataBlock) []byte {
	file := []byte("fLaC")
	for i, block := range blocks {
		kind := block.kind
		if i == len(blocks)-1 {
			kind |= 0x80
		}
		length := len(block.data)
		file = append(file, kind, byte(length>>16), byte(length>>8), byte(length))
		file = append(file, block.data...)
	}
	return file
}

func streamInfo(rate, depth, channels, samples uint64) []byte {
	stream := make([]byte, 34)
	properties := rate<<44 | (channels-1)<<41 | (depth-1)<<36 | samples
	binary.BigEndian.PutUint64(stream[10:], properties)
	return stream
}

const testVendor = "Tonary probe tests"

func comments(values ...string) []byte {
	data := binary.LittleEndian.AppendUint32(nil, uint32(len(testVendor)))
	data = append(data, testVendor...)
	data = binary.LittleEndian.AppendUint32(data, uint32(len(values)))
	for _, value := range values {
		data = binary.LittleEndian.AppendUint32(data, uint32(len(value)))
		data = append(data, value...)
	}
	return data
}

func pictureBlockData(mediaType, description string, payload []byte) []byte {
	data := binary.BigEndian.AppendUint32(nil, 3)
	data = binary.BigEndian.AppendUint32(data, uint32(len(mediaType)))
	data = append(data, mediaType...)
	data = binary.BigEndian.AppendUint32(data, uint32(len(description)))
	data = append(data, description...)
	for _, field := range []uint32{120, 80, 24, 0, uint32(len(payload))} {
		data = binary.BigEndian.AppendUint32(data, field)
	}
	return append(data, payload...)
}

func fileWithLargePicture() []byte {
	return flacFile(
		metadataBlock{streamInfoBlock, streamInfo(44100, 16, 2, 1000)},
		metadataBlock{commentBlock, comments("TITLE=Track")},
		metadataBlock{pictureBlock, pictureBlockData("image/png", "cover", bytes.Repeat([]byte{0x5a}, 2*readBufferSize+7))},
	)
}
