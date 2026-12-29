// Package probe reads bounded media evidence from already opened files.
package probe

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	readBufferSize    = 32 << 10
	maxMetadataBlocks = 1024
	maxComments       = 4096
	maxCommentBytes   = 256 << 10
	maxCommentText    = 1 << 20
	maxPictures       = 64
	maxMediaTypeBytes = 256
	maxDiagnostics    = 64
)

// ParserVersion identifies the probe semantics. Raise it whenever any input's result would change.
const ParserVersion = 1

type Format string

const (
	FormatUnknown Format = ""
	FormatFLAC    Format = "flac"
)

// Result is evidence from the file's metadata. Zero technical properties are unknown.
type Result struct {
	Format        Format
	Codec         string
	ParserVersion int
	SampleRate    int
	BitDepth      int
	Channels      int
	TotalSamples  uint64
	Tags          []Tag
	Pictures      []Picture
	Diagnostics   []Diagnostic
}

// Tag is one source occurrence. Name and Value preserve bytes, including invalid UTF-8.
// Malformed reports a missing separator or invalid UTF-8. Without a separator,
// Name is empty and Value contains the entire comment.
type Tag struct {
	Name      string
	Value     string
	Malformed bool
}

// Picture describes embedded picture data. Width and Height are the file's declarations.
type Picture struct {
	Type       uint32
	MediaType  string
	Width      uint32
	Height     uint32
	ByteLength int64
	SHA256     [sha256.Size]byte
	start, end int64
}

// Open reads the picture payload from the same opened file used by Quick.
// For a linked picture (media type "-->"), the payload is the link text.
func (p Picture) Open(ctx context.Context, file io.ReaderAt) io.Reader {
	return &boundedReader{ctx: ctx, file: file, offset: p.start, end: p.end}
}

// Diagnostic describes malformed or omitted evidence without including file text.
// Offset is a byte position and Declared is the relevant size or count, when available.
type Diagnostic struct {
	Code     string
	Offset   int64
	Declared int64
}

func (r *Result) diagnose(code string, offset, declared int64) {
	if len(r.Diagnostics) < maxDiagnostics {
		r.Diagnostics = append(r.Diagnostics, Diagnostic{Code: code, Offset: offset, Declared: declared})
		return
	}
	last := &r.Diagnostics[maxDiagnostics-1]
	if last.Code != "diagnostics_omitted" {
		// The marker takes the place of the last retained diagnostic.
		*last = Diagnostic{Code: "diagnostics_omitted", Offset: last.Offset}
	}
}

// Quick probes metadata within size, obtained by the caller from the opened file.
// An unsupported format is a result. Cancellation and read failures return a zero Result.
func Quick(ctx context.Context, file io.ReaderAt, size int64) (Result, error) {
	reader := &boundedReader{ctx: ctx, file: file, end: size}
	format, err := identify(reader)
	if err != nil {
		return Result{}, err
	}
	result := Result{Format: format, ParserVersion: ParserVersion}
	if format == FormatFLAC {
		result.Codec = "flac"
		if err := readFLAC(reader, &result); err != nil {
			return Result{}, err
		}
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	return result, nil
}

func identify(reader *boundedReader) (Format, error) {
	const marker = "fLaC"
	if reader.remaining() < int64(len(marker)) {
		return FormatUnknown, nil
	}
	data, err := reader.readChunk(len(marker))
	if err != nil {
		return FormatUnknown, err
	}
	if string(data) == marker {
		return FormatFLAC, nil
	}
	return FormatUnknown, nil
}

// boundedReader is a cursor over the current file section. Skipping advances
// the cursor after a bounds check without reading the skipped bytes.
type boundedReader struct {
	ctx    context.Context
	file   io.ReaderAt
	offset int64
	end    int64
	buffer [readBufferSize]byte
}

func (r *boundedReader) remaining() int64 {
	return r.end - r.offset
}

func (r *boundedReader) Read(dst []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	if r.remaining() == 0 {
		return 0, io.EOF
	}
	size := min(int64(len(dst)), r.remaining(), readBufferSize)
	data, err := r.readChunk(int(size))
	return copy(dst, data), err
}

// readChunk borrows the buffer until the next read. The caller has checked
// that size fits the section and the buffer.
func (r *boundedReader) readChunk(size int) ([]byte, error) {
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}
	data := r.buffer[:size]
	if size == 0 {
		return data, nil
	}
	n, err := r.file.ReadAt(data, r.offset)
	if canceled := r.ctx.Err(); canceled != nil {
		return nil, canceled
	}
	// ReaderAt may return EOF together with all requested bytes.
	if errors.Is(err, io.EOF) {
		err = nil
	}
	if err == nil && n != size {
		err = io.ErrUnexpectedEOF
	}
	if err != nil {
		return nil, fmt.Errorf("read media at byte %d: %w", r.offset, err)
	}
	r.offset += int64(size)
	return data, nil
}

// readText retains exactly size bytes. The caller has checked the section and text bounds.
func (r *boundedReader) readText(size int64) (string, error) {
	if size <= readBufferSize {
		data, err := r.readChunk(int(size))
		return string(data), err
	}
	var text strings.Builder
	text.Grow(int(size))
	for size > 0 {
		data, err := r.readChunk(int(min(size, readBufferSize)))
		if err != nil {
			return "", err
		}
		text.Write(data)
		size -= int64(len(data))
	}
	return text.String(), nil
}
