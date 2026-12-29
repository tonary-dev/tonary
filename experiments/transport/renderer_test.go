package transport

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var pcm16 = Format{Rate: SampleRate, Channels: 2, Encoding: "s16le"}

func decodeTracks(t *testing.T, dir string) []byte {
	t.Helper()
	var pair []byte
	for _, name := range []string{"A.flac", "B.flac"} {
		cmd := exec.Command("flac", "-d", "--silent", "--force-raw-format", "--endian=little", "--sign=signed",
			"-c", filepath.Join(dir, name))
		pcm, err := cmd.Output()
		if err != nil {
			t.Fatalf("decode %s: %v", name, err)
		}
		if len(pcm) != TrackFrames*4 {
			t.Fatalf("decoded %s to %d bytes, want %d", name, len(pcm), TrackFrames*4)
		}
		pair = append(pair, pcm...)
	}
	return pair
}

func makePair(t *testing.T) []byte {
	t.Helper()
	dir := t.TempDir()
	WriteTracks(t, dir)
	return decodeTracks(t, dir)
}

func TestFixtureJoin(t *testing.T) {
	dir := os.Getenv("TONARY_TRANSPORT_TRACKS")
	if dir == "" {
		dir = t.TempDir()
	}
	WriteTracks(t, dir)
	c := capture{data: decodeTracks(t, dir), width: 2}
	for i, want := range join {
		index := joinStart + i
		if got := fixtureFrame(index); got != want {
			t.Errorf("source frame %d = %v, want %v", index, got, want)
		}
		if got, _ := c.frame(index); got != want {
			t.Errorf("decoded frame %d = %v, want %v", index, got, want)
		}
	}
}

func observeOutput(id string, data []byte) Output {
	return Output{
		Observation: Observation{Status: Observed}, ID: id, Boundary: "in-memory",
		Format: pcm16, PCM: id + ".pcm", data: data,
	}
}

func acknowledged(id, kind string, sent, reply int) Command {
	return Command{ID: id, Kind: kind, SentFrame: &sent, ReplyFrame: &reply, Result: "ok"}
}

// render inserts the trial events into a deterministic capture clock.
func render(pair []byte, trial Trial, family AddressFamily, replayOnResend bool) Report {
	zero := 0
	r := Report{
		Trial: trial, AddressFamily: family, Candidate: "controlled", Version: "1",
		PositionError: &zero,
		Commands: Commands{Observation: Observation{Status: Observed}, Entries: []Command{
			acknowledged("start-1", "start", 0, 0),
		}},
		Route:     Route{Observation: Observation{Status: Unavailable, Reason: "controlled renderer opens no sockets"}},
		Discovery: Discovery{Observation: Observation{Status: Unavailable, Reason: "controlled renderer sends no packets"}},
	}
	if trial == DelayedReply {
		r.Commands.Entries[0].ReplyFrame = nil
		r.Commands.Entries[0].Result = "no-reply"
	}

	var primary []byte
	for source := 0; source < PairFrames; {
		captured := len(primary) / 4
		if trial.stopsPlayback() && captured == EventFrame {
			r.Commands.Entries = append(r.Commands.Entries, acknowledged("stop-1", string(trial), captured, captured))
			break
		}
		if trial == DelayedReply {
			switch captured {
			case ResendFrame:
				r.Commands.Entries = append(r.Commands.Entries, Command{
					ID: "start-1", Kind: "start", SentFrame: &captured, Result: "no-reply",
				})
				if replayOnResend {
					source = 0
				}
			case EventFrame:
				r.Commands.Entries[0] = acknowledged("start-1", "start", 0, captured)
				r.Commands.Entries[1].ReplyFrame = &captured
				r.Commands.Entries[1].Result = "ok"
			}
		}
		end := min(source+256, PairFrames)
		// Split blocks at events, which are on the capture clock.
		for _, event := range []int{ResendFrame, EventFrame} {
			if captured < event {
				end = min(end, source+event-captured)
				break
			}
		}
		primary = append(primary, pair[source*4:end*4]...)
		source = end
	}
	r.Outputs = append(r.Outputs, observeOutput("first", primary))
	if trial == ChangedOutput {
		r.Outputs = append(r.Outputs, observeOutput("second", make([]byte, 256*4)))
	}
	return r
}

func writeReport(t *testing.T, r Report) string {
	t.Helper()
	dir := t.TempDir()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "observation.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, output := range r.Outputs {
		if output.Status == Observed && output.PCM != "" {
			if err := os.WriteFile(filepath.Join(dir, output.PCM), output.data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir
}

func evaluateFiles(t *testing.T, r Report) Results {
	t.Helper()
	return evaluateDir(t, writeReport(t, r))
}

func evaluateDir(t *testing.T, dir string) Results {
	t.Helper()
	observation, err := ReadReport(dir)
	if err != nil {
		t.Fatal(err)
	}
	return Evaluate(observation)
}

func TestPrototypeReport(t *testing.T) {
	dir := os.Getenv("TONARY_TRANSPORT_REPORT")
	if dir == "" {
		t.Skip("set TONARY_TRANSPORT_REPORT to read a prototype report")
	}
	observation, err := ReadReport(dir)
	if err != nil {
		t.Fatal(err)
	}
	result, err := json.MarshalIndent(Evaluate(observation), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("\n%s", result)
}

func TestEvaluation(t *testing.T) {
	pair := makePair(t)
	for _, tc := range []struct {
		name string
		run  func(*testing.T, []byte)
	}{
		{"trials", checkTrials},
		{"sample defects", checkSampleDefects},
		{"sample values", checkSampleValues},
		{"wider capture", checkWiderCapture},
		{"unavailable capture", checkUnavailableCapture},
		{"invalid reports", checkInvalidReports},
		{"delayed start", checkDelayedStart},
		{"stopped capture", checkStoppedCapture},
		{"network observations", checkNetworkObservations},
	} {
		t.Run(tc.name, func(t *testing.T) { tc.run(t, pair) })
	}
}

func checkTrials(t *testing.T, pair []byte) {
	for _, family := range []AddressFamily{IPv4, IPv6} {
		for _, trial := range []Trial{Continuous, DelayedReply, Cancel, ChangedOutput} {
			t.Run(string(family)+"/"+string(trial), func(t *testing.T) {
				r := render(pair, trial, family, false)
				// The capture can contain idle frames before and after the audio.
				r.Outputs[0].data = append(make([]byte, 24), r.Outputs[0].data...)
				r.Outputs[0].data = append(r.Outputs[0].data, make([]byte, 16)...)
				got := evaluateFiles(t, r)
				if got.Samples.Verdict != Pass || got.Commands.Verdict != Pass ||
					got.Route.Verdict != Unmeasured || got.Discovery.Verdict != Unmeasured {
					t.Fatalf("unexpected results: %+v", got)
				}
			})
		}
	}
}

func requireDifference(t *testing.T, result Result, kind DifferenceKind, index int, output string) *Difference {
	t.Helper()
	d := result.Difference
	if result.Verdict != Fail || d == nil || d.Kind != kind || d.Frame != index || d.Output != output {
		t.Fatalf("got %+v (%+v), want %s at %s frame %d", result, d, kind, output, index)
	}
	return d
}

func removeFrame(data []byte, i int) []byte {
	return append(data[:i*4], data[(i+1)*4:]...)
}

func insertFrame(data []byte, i int, frame []byte) []byte {
	pos := i * 4
	result := make([]byte, 0, len(data)+4)
	result = append(result, data[:pos]...)
	result = append(result, frame...)
	return append(result, data[pos:]...)
}

func swapChannels(data []byte, first int) []byte {
	for i := first * 4; i < len(data); i += 4 {
		data[i], data[i+2] = data[i+2], data[i]
		data[i+1], data[i+3] = data[i+3], data[i+1]
	}
	return data
}

func attenuateB(data []byte) []byte {
	for i := TrackFrames * 4; i < len(data); i += 2 {
		sample := int32(int16(binary.LittleEndian.Uint16(data[i:])))
		binary.LittleEndian.PutUint16(data[i:], uint16(sample*99/100))
	}
	return data
}

func checkSampleDefects(t *testing.T, pair []byte) {
	for _, tc := range []struct {
		name  string
		kind  DifferenceKind
		index int
		edit  func([]byte) []byte
	}{
		{"whole pair swapped", Swapped, 0, func(p []byte) []byte { return swapChannels(p, 0) }},
		{"B swapped", Swapped, TrackFrames, func(p []byte) []byte { return swapChannels(p, TrackFrames) }},
		{"B attenuated", Altered, TrackFrames, attenuateB},
		{"one sample altered", Altered, 123, func(p []byte) []byte { p[123*4]++; return p }},
		{"A last missing", Missing, TrackFrames - 1, func(p []byte) []byte { return removeFrame(p, TrackFrames-1) }},
		{"A last duplicated", Duplicated, TrackFrames, func(p []byte) []byte {
			return insertFrame(p, TrackFrames, p[(TrackFrames-1)*4:TrackFrames*4])
		}},
		{"B first missing", Missing, TrackFrames, func(p []byte) []byte { return removeFrame(p, TrackFrames) }},
		{"B first duplicated", Duplicated, TrackFrames + 1, func(p []byte) []byte {
			return insertFrame(p, TrackFrames+1, p[TrackFrames*4:(TrackFrames+1)*4])
		}},
		{"silence at join", Gap, TrackFrames, func(p []byte) []byte { return insertFrame(p, TrackFrames, make([]byte, 4)) }},
		{"capture empty", WrongLength, 0, func([]byte) []byte { return nil }},
		{"capture short", WrongLength, PairFrames - 1, func(p []byte) []byte { return p[:len(p)-4] }},
		{"partial frame", WrongFormat, PairFrames - 1, func(p []byte) []byte { return p[:len(p)-1] }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := render(pair, Continuous, IPv4, false)
			dir := writeReport(t, r)
			path := filepath.Join(dir, r.Outputs[0].PCM)
			pcm, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, tc.edit(pcm), 0o600); err != nil {
				t.Fatal(err)
			}
			requireDifference(t, evaluateDir(t, dir).Samples, tc.kind, tc.index, "first")
		})
	}
}

func checkSampleValues(t *testing.T, pair []byte) {
	r := render(pair, Continuous, IPv4, false)
	r.Outputs[0].data = swapChannels(r.Outputs[0].data, TrackFrames)
	d := requireDifference(t, evaluateFiles(t, r).Samples, Swapped, TrackFrames, "first")
	want, got := (Frame{-3000, 4000}), (Frame{4000, -3000})
	if d.Expected == nil || *d.Expected != want || d.Actual == nil || *d.Actual != got {
		t.Fatalf("wrong expected or actual values: %+v", d)
	}
}

func checkWiderCapture(t *testing.T, pair []byte) {
	for _, tc := range []struct {
		encoding string
		padding  int
	}{{"s24le", 1}, {"s32le", 2}} {
		t.Run(tc.encoding, func(t *testing.T) {
			r := render(pair, Continuous, IPv4, false)
			o := &r.Outputs[0]
			o.Format.Encoding = tc.encoding
			o.data = nil
			for i := 0; i < len(pair); i += 2 {
				o.data = append(o.data, make([]byte, tc.padding)...)
				o.data = append(o.data, pair[i:i+2]...)
			}
			if got := evaluateFiles(t, r).Samples; got.Verdict != Pass {
				t.Fatalf("exact wider capture: %+v (%+v)", got, got.Difference)
			}
			o.data[TrackFrames*2*(tc.padding+2)] = 1
			requireDifference(t, evaluateFiles(t, r).Samples, Altered, TrackFrames, "first")
			o.Format.Rate = 48_000
			requireDifference(t, evaluateFiles(t, r).Samples, WrongFormat, 0, "first")
		})
	}
}
