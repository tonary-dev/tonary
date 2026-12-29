package probe

import (
	"crypto/sha256"
	"encoding/binary"
	"strings"
	"unicode/utf8"
)

// FLAC metadata block types and layouts are defined in RFC 9639, section 8.
const (
	streamInfoBlock = 0
	commentBlock    = 4
	pictureBlock    = 6
	invalidBlock    = 127
	streamInfoSize  = 34
)

type flacProbe struct {
	reader           *boundedReader
	result           *Result
	seenCommentBlock bool
	commentsVisited  int
	commentText      int64
}

func readFLAC(reader *boundedReader, result *Result) error {
	probe := flacProbe{reader: reader, result: result}
	fileEnd := reader.end
	for block := range maxMetadataBlocks {
		blockOffset := reader.offset
		if reader.remaining() < 4 {
			result.diagnose("block_header_truncated", blockOffset, 4)
			return nil
		}
		header, err := reader.readChunk(4)
		if err != nil {
			return err
		}
		last := header[0]&0x80 != 0
		kind := header[0] & 0x7f
		length := int64(binary.BigEndian.Uint32(header) & 0xffffff)
		truncated := length > reader.remaining()
		if truncated {
			result.diagnose("block_truncated", blockOffset, length)
		}
		if block == 0 && kind != streamInfoBlock {
			result.diagnose("streaminfo_missing", blockOffset, 0)
		}
		reader.end = reader.offset + min(length, reader.remaining())
		switch {
		case kind == streamInfoBlock && block == 0:
			if err := probe.readStreamInfo(blockOffset, length); err != nil {
				return err
			}
		case kind == commentBlock:
			if probe.seenCommentBlock {
				result.diagnose("comments_repeated", blockOffset, length)
			}
			probe.seenCommentBlock = true
			if err := probe.readComments(); err != nil {
				return err
			}
		case kind == pictureBlock && !truncated:
			if err := probe.readPicture(blockOffset); err != nil {
				return err
			}
		case kind == invalidBlock:
			result.diagnose("block_type_invalid", blockOffset, length)
			return nil
		}
		if last || truncated {
			return nil
		}
		reader.offset = reader.end
		reader.end = fileEnd
	}
	result.diagnose("block_limit", reader.offset, maxMetadataBlocks)
	return nil
}

func (p *flacProbe) readStreamInfo(blockOffset, length int64) error {
	if length != streamInfoSize || p.reader.remaining() < streamInfoSize {
		p.result.diagnose("streaminfo_length", blockOffset, length)
		return nil
	}
	data, err := p.reader.readChunk(streamInfoSize)
	if err != nil {
		return err
	}
	// The fields follow the block-size and frame-size fields, at byte 10.
	properties := binary.BigEndian.Uint64(data[10:18])
	rate := int(properties >> 44)
	depth := int((properties>>36)&0x1f) + 1
	if rate == 0 || depth < 4 {
		p.result.diagnose("streaminfo_properties", blockOffset, length)
		return nil
	}
	p.result.SampleRate = rate
	p.result.BitDepth = depth
	p.result.Channels = int((properties>>41)&7) + 1
	p.result.TotalSamples = properties & ((1 << 36) - 1)
	return nil
}

func (p *flacProbe) readComments() error {
	r := p.reader
	vendorOffset := r.offset
	if r.remaining() < 4 {
		p.result.diagnose("comment_vendor_length", vendorOffset, 4)
		return nil
	}
	data, err := r.readChunk(4)
	if err != nil {
		return err
	}
	vendorLength := int64(binary.LittleEndian.Uint32(data))
	if vendorLength > r.remaining() {
		p.result.diagnose("comment_vendor_length", vendorOffset, vendorLength)
		return nil
	}
	r.offset += vendorLength
	countOffset := r.offset
	if r.remaining() < 4 {
		p.result.diagnose("comment_count_missing", countOffset, 4)
		return nil
	}
	data, err = r.readChunk(4)
	if err != nil {
		return err
	}
	count := int64(binary.LittleEndian.Uint32(data))
	for range count {
		if r.remaining() < 4 {
			p.result.diagnose("comment_count_mismatch", countOffset, count)
			return nil
		}
		if p.commentsVisited == maxComments {
			p.result.diagnose("comment_count_limit", countOffset, count)
			return nil
		}
		p.commentsVisited++
		commentOffset := r.offset
		data, err := r.readChunk(4)
		if err != nil {
			return err
		}
		length := int64(binary.LittleEndian.Uint32(data))
		if length > r.remaining() {
			p.result.diagnose("comment_length", commentOffset, length)
			return nil
		}
		if length > maxCommentBytes || length > maxCommentText-p.commentText {
			p.result.diagnose("comment_text_limit", commentOffset, length)
			r.offset += length
			continue
		}
		if err := p.readTag(commentOffset, length); err != nil {
			return err
		}
	}
	if r.remaining() != 0 {
		p.result.diagnose("comment_count_mismatch", countOffset, count)
	}
	return nil
}

func (p *flacProbe) readTag(offset, length int64) error {
	text, err := p.reader.readText(length)
	if err != nil {
		return err
	}
	name, value, hasSeparator := strings.Cut(text, "=")
	if !hasSeparator {
		p.result.diagnose("comment_missing_separator", offset, length)
		name, value = "", text
	}
	validUTF8 := utf8.ValidString(text)
	if !validUTF8 {
		p.result.diagnose("comment_invalid_utf8", offset, length)
	}
	p.result.Tags = append(p.result.Tags, Tag{Name: name, Value: value, Malformed: !hasSeparator || !validUTF8})
	p.commentText += length
	return nil
}

func (p *flacProbe) readPicture(blockOffset int64) error {
	r := p.reader
	if len(p.result.Pictures) == maxPictures {
		p.result.diagnose("picture_count_limit", blockOffset, maxPictures)
		return nil
	}
	if r.remaining() < 8 {
		p.result.diagnose("picture_header_truncated", r.offset, 8)
		return nil
	}
	data, err := r.readChunk(8)
	if err != nil {
		return err
	}
	kind := binary.BigEndian.Uint32(data)
	mediaLength := int64(binary.BigEndian.Uint32(data[4:]))
	if mediaLength > r.remaining() || mediaLength > maxMediaTypeBytes {
		p.result.diagnose("picture_media_type_length", r.offset-4, mediaLength)
		return nil
	}
	if r.remaining()-mediaLength < 4 {
		p.result.diagnose("picture_header_truncated", r.offset+mediaLength, 4)
		return nil
	}
	mediaType, err := r.readText(mediaLength)
	if err != nil {
		return err
	}
	data, err = r.readChunk(4)
	if err != nil {
		return err
	}
	descriptionLength := int64(binary.BigEndian.Uint32(data))
	if descriptionLength > r.remaining() {
		p.result.diagnose("picture_description_length", r.offset-4, descriptionLength)
		return nil
	}
	r.offset += descriptionLength
	if r.remaining() < 20 {
		p.result.diagnose("picture_header_truncated", r.offset, 20)
		return nil
	}
	// Width, height, color depth, palette size and payload length follow the description.
	data, err = r.readChunk(20)
	if err != nil {
		return err
	}
	length := int64(binary.BigEndian.Uint32(data[16:]))
	if length > r.remaining() {
		p.result.diagnose("picture_data_length", r.offset-4, length)
		return nil
	}
	picture := Picture{
		Type:       kind,
		MediaType:  mediaType,
		Width:      binary.BigEndian.Uint32(data),
		Height:     binary.BigEndian.Uint32(data[4:]),
		ByteLength: length,
		start:      r.offset,
		end:        r.offset + length,
	}
	digest := sha256.New()
	for r.offset < picture.end {
		data, err := r.readChunk(int(min(picture.end-r.offset, readBufferSize)))
		if err != nil {
			return err
		}
		digest.Write(data)
	}
	copy(picture.SHA256[:], digest.Sum(nil))
	p.result.Pictures = append(p.result.Pictures, picture)
	return nil
}
