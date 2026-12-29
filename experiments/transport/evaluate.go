package transport

import "fmt"

type Verdict string

const (
	Pass       Verdict = "pass"
	Fail       Verdict = "fail"
	Unmeasured Verdict = "unavailable"
)

type Result struct {
	Verdict    Verdict     `json:"verdict"`
	Detail     string      `json:"detail,omitempty"`
	Difference *Difference `json:"difference,omitempty"`
}

type Results struct {
	Samples   Result `json:"samples"`
	Commands  Result `json:"commands"`
	Route     Result `json:"route"`
	Discovery Result `json:"discovery"`
}

// Evaluate checks a report loaded by ReadReport.
func Evaluate(r Report) Results {
	return Results{
		Samples:   evaluateSamples(r),
		Commands:  evaluateCommands(r),
		Route:     evaluateRoute(r),
		Discovery: evaluateDiscovery(r),
	}
}

func evaluateCommands(r Report) Result {
	if r.Commands.Status != Observed {
		return Result{Verdict: Unmeasured, Detail: r.Commands.Reason}
	}
	entries := r.Commands.Entries
	want := 1
	if r.Trial != Continuous {
		want = 2
	}
	if len(entries) != want {
		return Result{Verdict: Fail, Detail: fmt.Sprintf("expected %d command attempts, observed %d", want, len(entries))}
	}
	for _, command := range entries {
		if command.ID == "" || command.SentFrame == nil || *command.SentFrame < 0 {
			return Result{Verdict: Fail, Detail: "command is missing an ID or a valid sent frame"}
		}
		if command.ReplyFrame == nil {
			if command.Result != "no-reply" {
				return Result{Verdict: Fail, Detail: "command without a reply must report no-reply"}
			}
		} else if *command.ReplyFrame < 0 || *command.SentFrame-*command.ReplyFrame > *r.PositionError {
			return Result{Verdict: Fail, Detail: "command reply precedes its send"}
		}
	}
	start := entries[0]
	if start.Kind != "start" || *start.SentFrame != 0 || start.ReplyFrame == nil || start.Result != "ok" {
		return Result{Verdict: Fail, Detail: "expected a successful start sent at frame 0"}
	}
	switch r.Trial {
	case DelayedReply:
		retry := entries[1]
		if retry.Kind != "start" || retry.ID != start.ID || *retry.SentFrame == 0 || *retry.SentFrame >= EventFrame {
			return Result{Verdict: Fail, Detail: "expected a resend with the original start ID before frame 11025"}
		}
		if *retry.SentFrame-*start.ReplyFrame > *r.PositionError {
			return Result{Verdict: Fail, Detail: "start reply arrived before the resend"}
		}
		if EventFrame-*start.ReplyFrame > *r.PositionError {
			return Result{Verdict: Fail, Detail: "start reply was not held until frame 11025"}
		}
		if retry.ReplyFrame != nil && (retry.Result != "ok" || EventFrame-*retry.ReplyFrame > *r.PositionError) {
			return Result{Verdict: Fail, Detail: "resent start returned an early or unsuccessful reply"}
		}
	case Cancel, ChangedOutput:
		stop := entries[1]
		offset := *stop.SentFrame - EventFrame
		if stop.Kind != string(r.Trial) || stop.ID == start.ID ||
			offset < -*r.PositionError || offset > *r.PositionError ||
			stop.ReplyFrame == nil || stop.Result != "ok" {
			return Result{Verdict: Fail, Detail: fmt.Sprintf("expected a successful %s sent at frame %d", r.Trial, EventFrame)}
		}
	}
	return Result{Verdict: Pass}
}

func evaluateRoute(r Report) Result {
	if r.Route.Status != Observed {
		return Result{Verdict: Unmeasured, Detail: r.Route.Reason}
	}
	peers, _ := TrialPeers(r.AddressFamily)
	if r.Route.Configured != peers.Server && r.Route.Configured != peers.Player {
		return Result{Verdict: Fail, Detail: fmt.Sprintf("configured peer %v is outside the trial", r.Route.Configured)}
	}
	if r.Route.Connected != r.Route.Configured {
		return Result{Verdict: Fail, Detail: fmt.Sprintf("connected peer %v differs from configured peer %v", r.Route.Connected, r.Route.Configured)}
	}
	return Result{Verdict: Pass}
}

func evaluateDiscovery(r Report) Result {
	if r.Discovery.Status != Observed {
		return Result{Verdict: Unmeasured, Detail: r.Discovery.Reason}
	}
	if *r.Discovery.Datagrams != 0 {
		return Result{Verdict: Fail, Detail: fmt.Sprintf("sent %d UDP datagrams to multicast addresses", *r.Discovery.Datagrams)}
	}
	return Result{Verdict: Pass}
}
