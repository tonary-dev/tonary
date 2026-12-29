// Package transport defines the inputs and evidence checks for the playback
// transport experiments.
package transport

import "net/netip"

const (
	SampleRate  = 44_100
	TrackFrames = 22_050
	PairFrames  = 2 * TrackFrames
	EventFrame  = TrackFrames / 2
	ResendFrame = EventFrame / 2
)

type Trial string

const (
	Continuous    Trial = "continuous"
	DelayedReply  Trial = "delayed-reply"
	Cancel        Trial = "cancel"
	ChangedOutput Trial = "changed-output"
)

func (t Trial) valid() bool {
	switch t {
	case Continuous, DelayedReply, Cancel, ChangedOutput:
		return true
	}
	return false
}

func (t Trial) stopsPlayback() bool {
	return t == Cancel || t == ChangedOutput
}

type AddressFamily string

const (
	IPv4 AddressFamily = "ipv4"
	IPv6 AddressFamily = "ipv6"
)

type Peers struct {
	Server, Player netip.Addr
}

func TrialPeers(family AddressFamily) (Peers, bool) {
	switch family {
	case IPv4:
		return Peers{netip.MustParseAddr("192.0.2.2"), netip.MustParseAddr("198.51.100.2")}, true
	case IPv6:
		return Peers{netip.MustParseAddr("2001:db8:1::2"), netip.MustParseAddr("2001:db8:2::2")}, true
	}
	return Peers{}, false
}

// Frame contains signed stereo sample values in left, right order.
type Frame [2]int32

func fixtureFrame(i int) Frame {
	if i < TrackFrames {
		return Frame{int32(1000 + i), -int32(2000 + i)}
	}
	i -= TrackFrames
	return Frame{-int32(3000 + i), int32(4000 + i)}
}

const joinStart = TrackFrames - 4

// These values are independent of the generator and of any FLAC decode.
var join = [...]Frame{
	{23046, -24046}, {23047, -24047}, {23048, -24048}, {23049, -24049},
	{-3000, 4000}, {-3001, 4001}, {-3002, 4002}, {-3003, 4003},
}
