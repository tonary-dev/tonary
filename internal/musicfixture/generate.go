package musicfixture

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const coverName = "cover.png"

// Generate writes the fixture library into dir and returns its manifest.
// It creates missing directories and fails the test on any existing file at a
// fixture path or on any filesystem or encoder error.
func Generate(tb testing.TB, dir string) []File {
	tb.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		tb.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		tb.Fatal(err)
	}
	defer root.Close()

	scratch := tb.TempDir()
	files := Manifest()
	for i, f := range files {
		var (
			data []byte
			err  error
		)
		switch {
		case f.DuplicateOf != "":
			data, err = root.ReadFile(f.DuplicateOf)
		case f.Damage == DamageCorrupt:
			data = make([]byte, 32*1024)
		default:
			data, err = encode(tb, scratch, strconv.Itoa(i)+path.Ext(f.Path), f)
		}
		if err != nil {
			tb.Fatalf("generate %s: %v", f.Path, err)
		}
		if err := writeFixture(root, f.Path, data); err != nil {
			tb.Fatalf("write fixture %s: %v", f.Path, err)
		}
	}
	return files
}

func writeFixture(root *os.Root, name string, data []byte) error {
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	out, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = out.Write(data)
	return errors.Join(err, out.Close())
}

func encode(tb testing.TB, dir, output string, f File) ([]byte, error) {
	if len(f.Artwork) > 0 {
		if err := os.WriteFile(filepath.Join(dir, coverName), f.Artwork, 0o644); err != nil {
			return nil, err
		}
	}

	pcm := synthesize(f)
	var tool string
	var args []string
	if f.Codec == "flac" {
		tool = "flac"
		args = flacArgs(f, output, len(pcm))
	} else {
		tool = "ffmpeg"
		args = ffmpegArgs(f, output)
	}
	cmd := exec.CommandContext(tb.Context(), tool, args...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(pcm)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%s: %w\n%s", tool, err, out)
	}

	data, err := os.ReadFile(filepath.Join(dir, output))
	if err != nil {
		return nil, err
	}
	switch f.Damage {
	case DamageMalformedTags:
		for _, tag := range f.Tags {
			raw := tag.comment()
			placeholder := safeComment(tag)
			if raw == placeholder {
				continue
			}
			if len(raw) != len(placeholder) || bytes.Count(data, []byte(placeholder)) != 1 {
				return nil, fmt.Errorf("expected one same-length placeholder %q for comment %q", placeholder, raw)
			}
			copy(data[bytes.Index(data, []byte(placeholder)):], raw)
		}
	case DamageTruncated:
		data = data[:len(data)/2]
	}
	return data, nil
}

func synthesize(f File) []byte {
	depth := cmp.Or(f.BitDepth, 16)
	pcm := make([]byte, 0, f.SourceSamples*f.Channels*(depth/8))
	amplitude := int64(1) << (depth - 2)
	for frame := range f.SourceSamples {
		for channel := range f.Channels {
			pitch := 160 + 13*f.AudioID + 37*channel
			phase := (frame*pitch + f.SampleRate/4) % f.SampleRate
			level := f.SampleRate - 4*min(phase, f.SampleRate-phase)
			sample := int32(int64(level) * amplitude / int64(f.SampleRate))
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(sample))
			if depth == 24 {
				pcm = append(pcm, byte(sample>>16))
			}
		}
	}
	return pcm
}

func flacArgs(f File, output string, inputSize int) []string {
	args := []string{
		"--silent", "--force-raw-format", "--endian=little", "--sign=signed",
		"--channels=" + strconv.Itoa(f.Channels),
		"--bps=" + strconv.Itoa(f.BitDepth),
		"--sample-rate=" + strconv.Itoa(f.SampleRate),
		"--input-size=" + strconv.Itoa(inputSize),
		"--no-padding", "--no-utf8-convert",
	}
	for _, tag := range f.Tags {
		args = append(args, "--tag="+safeComment(tag))
	}
	if len(f.Artwork) > 0 {
		args = append(args, "--picture="+coverName)
	}
	return append(args, "-o", output, "-")
}

func safeComment(tag Tag) string {
	// Give the encoder well-formed comments of the same byte length.
	if tag.Name == "" {
		return strings.Replace(tag.Value, ":", "=", 1)
	}
	return strings.ToValidUTF8(tag.comment(), "~")
}

func ffmpegArgs(f File, output string) []string {
	args := []string{
		"-hide_banner", "-loglevel", "error", "-n",
		"-f", "s16le", "-ar", strconv.Itoa(f.SampleRate), "-ac", strconv.Itoa(f.Channels), "-i", "pipe:0",
	}
	if len(f.Artwork) > 0 {
		args = append(args, "-i", coverName)
	}
	args = append(args, "-map", "0:a")
	if len(f.Artwork) > 0 {
		args = append(args, "-map", "1:v", "-c:v", "copy", "-disposition:v", "attached_pic")
	}
	encoder := f.Codec
	switch f.Codec {
	case "mp3":
		encoder = "libmp3lame"
	case "vorbis":
		encoder = "libvorbis"
	}
	args = append(args, "-c:a", encoder, "-fflags", "+bitexact", "-flags:a", "+bitexact", "-threads", "1")
	for _, tag := range f.Tags {
		args = append(args, "-metadata", ffmpegTagKey(tag.Name)+"="+tag.Value)
	}
	return append(args, output)
}

func ffmpegTagKey(name string) string {
	switch name {
	case "ALBUMARTIST":
		return "album_artist"
	case "DISCNUMBER":
		return "disc"
	case "TRACKNUMBER":
		return "track"
	default:
		return strings.ToLower(name)
	}
}

func coverPNG() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 24, 24))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{R: 26, G: 44, B: 66, A: 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(4, 5, 15, 15), image.NewUniform(color.RGBA{R: 240, G: 159, B: 76, A: 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(10, 11, 20, 20), image.NewUniform(color.RGBA{R: 92, G: 190, B: 175, A: 255}), image.Point{}, draw.Src)
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, img); err != nil {
		panic(err) // The fixed image and bytes.Buffer cannot fail.
	}
	return pngBytes.Bytes()
}
