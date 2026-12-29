package transport

import "encoding/binary"

type DifferenceKind string

const (
	Missing     DifferenceKind = "missing"
	Duplicated  DifferenceKind = "duplicated"
	Gap         DifferenceKind = "gap"
	Swapped     DifferenceKind = "swapped channels"
	Altered     DifferenceKind = "altered value"
	WrongLength DifferenceKind = "wrong length"
	WrongFormat DifferenceKind = "wrong format"
)

type Difference struct {
	Output   string         `json:"output"`
	Frame    int            `json:"frame"`
	Kind     DifferenceKind `json:"kind"`
	Expected *Frame         `json:"expected"`
	Actual   *Frame         `json:"actual"`
}

func sampleFailure(o Output, i int, kind DifferenceKind, expected, actual *Frame, detail string) Result {
	return Result{
		Verdict: Fail, Detail: detail,
		Difference: &Difference{Output: o.ID, Frame: i, Kind: kind, Expected: expected, Actual: actual},
	}
}

func evaluateSamples(r Report) Result {
	want := 1
	if r.Trial == ChangedOutput {
		want = 2
	}
	if len(r.Outputs) != want {
		return sampleFailure(Output{}, 0, WrongLength, nil, nil, "unexpected number of outputs")
	}
	result := Result{Verdict: Pass}
	for i, o := range r.Outputs {
		check := checkOutput(r, o, i == 0)
		if check.Verdict == Fail {
			return check
		}
		if check.Verdict == Unmeasured && result.Verdict == Pass {
			result = check
		}
	}
	return result
}

type capture struct {
	data  []byte
	width int
}

func (c capture) frame(i int) (value Frame, exact bool) {
	pos := i * c.width * 2
	exact = true
	for channel := range value {
		p := c.data[pos+channel*c.width:]
		switch c.width {
		case 2:
			value[channel] = int32(int16(binary.LittleEndian.Uint16(p)))
		case 3:
			value[channel] = int32(uint32(p[0])<<8|uint32(p[1])<<16|uint32(p[2])<<24) >> 8
			exact = exact && p[0] == 0
		case 4:
			value[channel] = int32(binary.LittleEndian.Uint32(p))
			exact = exact && p[0] == 0 && p[1] == 0
		}
	}
	if exact {
		for channel := range value {
			value[channel] >>= 8 * (c.width - 2)
		}
	}
	return value, exact
}

func (c capture) trimSilence() capture {
	stride := c.width * 2
	first, end := 0, len(c.data)/stride
	for first < end {
		frame, _ := c.frame(first)
		if frame != (Frame{}) {
			break
		}
		first++
	}
	for end > first {
		frame, _ := c.frame(end - 1)
		if frame != (Frame{}) {
			break
		}
		end--
	}
	c.data = c.data[first*stride : end*stride]
	return c
}

func checkOutput(r Report, o Output, primary bool) Result {
	if o.Status != Observed {
		return Result{Verdict: Unmeasured, Detail: o.ID + ": " + o.Reason}
	}
	var width int
	switch o.Format.Encoding {
	case "s16le":
		width = 2
	case "s24le":
		width = 3
	case "s32le":
		width = 4
	}
	if o.Format.Rate != SampleRate || o.Format.Channels != 2 || width == 0 {
		return sampleFailure(o, 0, WrongFormat, nil, nil, "expected stereo 44100 Hz signed integer PCM")
	}
	stride := 2 * width
	if len(o.data) == 0 {
		want := Frame{}
		if primary {
			want = expectedFrame(0)
		}
		return sampleFailure(o, 0, WrongLength, &want, nil, "capture contains no frames")
	}
	if len(o.data)%stride != 0 {
		return sampleFailure(o, len(o.data)/stride, WrongFormat, nil, nil, "PCM ends with a partial frame")
	}
	c := (capture{data: o.data, width: width}).trimSilence()
	n := len(c.data) / stride
	if !primary {
		if n > 0 {
			silence := Frame{}
			actual, exact := c.frame(0)
			if !exact {
				return sampleFailure(o, 0, Altered, &silence, &actual, "unexpected audio with non-zero discarded bits")
			}
			return sampleFailure(o, 0, WrongLength, &silence, &actual, "audio on the newly selected output")
		}
		return Result{Verdict: Pass}
	}

	end := min(n, PairFrames)
	reply, hasReply := stopReply(r)
	if r.Trial.stopsPlayback() {
		end = min(end, PairFrames-1)
		if hasReply && end-reply > *r.PositionError {
			end = reply + *r.PositionError
		}
	}
	for i := 0; i < end; i++ {
		want := expectedFrame(i)
		actual, exact := c.frame(i)
		if !exact {
			return sampleFailure(o, i, Altered, &want, &actual, "raw container values have non-zero discarded bits")
		}
		if actual != want {
			return sampleFailure(o, i, classifyDifference(i, want, actual), &want, &actual, "")
		}
	}
	if n > end {
		actual, exact := c.frame(end)
		if r.Trial.stopsPlayback() {
			detail := "expected a prefix shorter than the pair"
			if hasReply && end-reply == *r.PositionError {
				detail = "audio after the stop reply"
			}
			return sampleFailure(o, end, WrongLength, nil, &actual, detail)
		}
		if exact && actual == expectedFrame(end-1) {
			return sampleFailure(o, end, Duplicated, nil, &actual, "repeated final frame")
		}
		return sampleFailure(o, end, WrongLength, nil, &actual, "audio after the end of the pair")
	}
	minimum := PairFrames
	if r.Trial.stopsPlayback() {
		minimum = EventFrame
	}
	if n < minimum {
		want := expectedFrame(n)
		return sampleFailure(o, n, WrongLength, &want, nil, "capture ended too early")
	}
	if r.Trial.stopsPlayback() && !hasReply {
		return Result{Verdict: Unmeasured, Detail: "cannot check for audio after the stop without a valid reply frame"}
	}
	return Result{Verdict: Pass}
}

func stopReply(r Report) (int, bool) {
	if r.Commands.Status == Observed && len(r.Commands.Entries) >= 2 {
		command := r.Commands.Entries[1]
		if command.Kind == string(r.Trial) && command.Result == "ok" &&
			command.ReplyFrame != nil && *command.ReplyFrame >= 0 {
			return *command.ReplyFrame, true
		}
	}
	return 0, false
}

func expectedFrame(i int) Frame {
	if i >= joinStart && i < joinStart+len(join) {
		return join[i-joinStart]
	}
	return fixtureFrame(i)
}

func classifyDifference(i int, want, actual Frame) DifferenceKind {
	switch {
	case actual == (Frame{}):
		return Gap
	case actual == (Frame{want[1], want[0]}):
		return Swapped
	case i > 0 && actual == expectedFrame(i-1):
		return Duplicated
	case i+1 < PairFrames && actual == expectedFrame(i+1):
		return Missing
	default:
		return Altered
	}
}
