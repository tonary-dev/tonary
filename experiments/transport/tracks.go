package transport

import (
	"bytes"
	"encoding/binary"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

// WriteTracks encodes the synthetic pair into A.flac and B.flac in dir.
func WriteTracks(t testing.TB, dir string) {
	t.Helper()
	for track, name := range []string{"A.flac", "B.flac"} {
		pcm := make([]byte, TrackFrames*4)
		for i := range TrackFrames {
			frame := fixtureFrame(track*TrackFrames + i)
			binary.LittleEndian.PutUint16(pcm[i*4:], uint16(frame[0]))
			binary.LittleEndian.PutUint16(pcm[i*4+2:], uint16(frame[1]))
		}
		cmd := exec.Command("flac", "--silent", "--force-raw-format", "--endian=little", "--sign=signed",
			"--channels=2", "--bps=16", "--sample-rate="+strconv.Itoa(SampleRate),
			"--input-size="+strconv.Itoa(len(pcm)), "--no-padding", "--no-utf8-convert",
			"-o", filepath.Join(dir, name), "-")
		cmd.Stdin = bytes.NewReader(pcm)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("encode %s: %v\n%s", name, err, out)
		}
	}
}
