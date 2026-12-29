package transport

import (
	"errors"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkUnavailableCapture(t *testing.T, pair []byte) {
	for _, trial := range []Trial{Continuous, ChangedOutput} {
		t.Run(string(trial), func(t *testing.T) {
			r := render(pair, trial, IPv4, false)
			last := len(r.Outputs) - 1
			r.Outputs[last] = Output{
				ID:          r.Outputs[last].ID,
				Observation: Observation{Status: Unavailable, Reason: "ALSA loopback device unavailable"},
			}
			results := evaluateFiles(t, r)
			if results.Samples.Verdict != Unmeasured || results.Commands.Verdict != Pass {
				t.Fatalf("unexpected results: %+v", results)
			}
		})
	}
}

func checkInvalidReports(t *testing.T, pair []byte) {
	for _, tc := range []struct {
		name string
		want string
		edit func(*Report)
	}{
		{"missing capture status", "output 0: invalid observation status", func(r *Report) { r.Outputs[0].Status = "" }},
		{"unknown commands status", "commands: invalid observation status", func(r *Report) { r.Commands.Status = "absent" }},
		{"missing route status", "route: invalid observation status", func(r *Report) { r.Route.Status = "" }},
		{"missing discovery status", "discovery: invalid observation status", func(r *Report) { r.Discovery.Status = "" }},
		{"unavailable without reason", "discovery: unavailable without a reason", func(r *Report) { r.Discovery.Reason = "" }},
		{"observed without PCM name", "requires a distinct PCM filename", func(r *Report) { r.Outputs[0].PCM = "" }},
		{"observed without multicast count", "requires a non-negative datagram count", func(r *Report) {
			r.Discovery = Discovery{Observation: Observation{Status: Observed}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := render(pair, Continuous, IPv4, false)
			tc.edit(&r)
			_, err := ReadReport(writeReport(t, r))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("read error = %v, want %q", err, tc.want)
			}
		})
	}
	t.Run("observed PCM file missing", func(t *testing.T) {
		r := render(pair, Continuous, IPv4, false)
		dir := writeReport(t, r)
		if err := os.Remove(filepath.Join(dir, r.Outputs[0].PCM)); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadReport(dir); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("read error = %v, want missing PCM error", err)
		}
	})
}

func checkDelayedStart(t *testing.T, pair []byte) {
	r := render(pair, DelayedReply, IPv4, true)
	results := evaluateFiles(t, r)
	requireDifference(t, results.Samples, Altered, ResendFrame, "first")
	if results.Commands.Verdict != Pass {
		t.Fatalf("valid commands: %+v", results.Commands)
	}

	r = render(pair, DelayedReply, IPv4, false)
	early := EventFrame - 2
	r.Commands.Entries[0].ReplyFrame = &early
	results = evaluateFiles(t, r)
	if results.Commands.Verdict != Fail || results.Samples.Verdict != Pass {
		t.Fatalf("early start reply: %+v", results)
	}

	period := 2
	r.PositionError = &period
	if got := evaluateFiles(t, r).Commands; got.Verdict != Pass {
		t.Fatalf("start reply within capture period: %+v", got)
	}
	late := EventFrame + 500
	r.Commands.Entries[0].ReplyFrame = &late
	if got := evaluateFiles(t, r).Commands; got.Verdict != Pass {
		t.Fatalf("start reply after the hold: %+v", got)
	}
	r.Commands.Entries[1].ID = "new-start"
	if got := evaluateFiles(t, r).Commands; got.Verdict != Fail {
		t.Fatalf("new start ID on resend: %+v", got)
	}
}

func checkStoppedCapture(t *testing.T, pair []byte) {
	for _, trial := range []Trial{Cancel, ChangedOutput} {
		t.Run(string(trial), func(t *testing.T) {
			r := render(pair, trial, IPv4, false)
			r.Outputs[0].data = pair[:(EventFrame+1)*4]
			requireDifference(t, evaluateFiles(t, r).Samples, WrongLength, EventFrame, "first")

			period := 1
			r.PositionError = &period
			if got := evaluateFiles(t, r).Samples; got.Verdict != Pass {
				t.Fatalf("stop within capture period: %+v", got)
			}

			reply := EventFrame + 10
			r.Commands.Entries[1].ReplyFrame = &reply
			r.Outputs[0].data = pair[:reply*4]
			if got := evaluateFiles(t, r); got.Samples.Verdict != Pass || got.Commands.Verdict != Pass {
				t.Fatalf("capture through stop reply: %+v", got)
			}

			for _, tc := range []struct {
				sent int
				want Verdict
			}{
				{EventFrame + period, Pass},
				{EventFrame + period + 1, Fail},
				{EventFrame - period, Pass},
				{EventFrame - period - 1, Fail},
			} {
				r.Commands.Entries[1].SentFrame = &tc.sent
				if got := evaluateFiles(t, r).Commands; got.Verdict != tc.want {
					t.Fatalf("stop sent at frame %d: %+v, want %s", tc.sent, got, tc.want)
				}
			}

			r.Commands = Commands{Observation: Observation{Status: Unavailable, Reason: "no command capture"}}
			results := evaluateFiles(t, r)
			if results.Samples.Verdict != Unmeasured || results.Commands.Verdict != Unmeasured {
				t.Fatalf("stop without command evidence: %+v", results)
			}
		})
	}

	r := render(pair, ChangedOutput, IPv4, false)
	r.Outputs[1].data = pair[EventFrame*4 : (EventFrame+1)*4]
	requireDifference(t, evaluateFiles(t, r).Samples, WrongLength, 0, "second")
	r.Outputs[1].data = nil
	requireDifference(t, evaluateFiles(t, r).Samples, WrongLength, 0, "second")
}

func checkNetworkObservations(t *testing.T, pair []byte) {
	for _, family := range []AddressFamily{IPv4, IPv6} {
		t.Run(string(family), func(t *testing.T) {
			r := render(pair, Continuous, family, false)
			peers, _ := TrialPeers(family)
			zero := 0
			r.Route = Route{Observation: Observation{Status: Observed}, Configured: peers.Server, Connected: peers.Server}
			r.Discovery = Discovery{Observation: Observation{Status: Observed}, Datagrams: &zero}
			if got := evaluateFiles(t, r); got.Route.Verdict != Pass || got.Discovery.Verdict != Pass {
				t.Fatalf("expected explicit route and no multicast: %+v", got)
			}

			r.Route.Connected = peers.Player
			one := 1
			r.Discovery.Datagrams = &one
			got := evaluateFiles(t, r)
			if got.Route.Verdict != Fail || got.Discovery.Verdict != Fail ||
				got.Samples.Verdict != Pass || got.Commands.Verdict != Pass {
				t.Fatalf("expected independent route and discovery failures: %+v", got)
			}

			r.Route.Configured = netip.MustParseAddr("127.0.0.1")
			r.Route.Connected = r.Route.Configured
			if got := evaluateFiles(t, r).Route; got.Verdict != Fail {
				t.Fatalf("non-trial configured peer: %+v", got)
			}
		})
	}
}
