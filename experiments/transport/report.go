package transport

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
)

type Status string

const (
	Observed    Status = "observed"
	Unavailable Status = "unavailable"
)

type Observation struct {
	Status Status `json:"status"`
	Reason string `json:"reason,omitempty"`
}

func (o Observation) validate() error {
	switch o.Status {
	case Observed:
		return nil
	case Unavailable:
		if strings.TrimSpace(o.Reason) != "" {
			return nil
		}
		return fmt.Errorf("unavailable without a reason")
	default:
		return fmt.Errorf("invalid observation status %q", o.Status)
	}
}

type Format struct {
	Rate     int    `json:"rate"`
	Channels int    `json:"channels"`
	Encoding string `json:"encoding"`
}

type Output struct {
	Observation
	ID       string `json:"id"`
	Boundary string `json:"boundary,omitempty"`
	Format   Format `json:"format,omitzero"`
	PCM      string `json:"pcm,omitempty"`

	data []byte
}

type Command struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	SentFrame  *int   `json:"sentFrame"`
	ReplyFrame *int   `json:"replyFrame"`
	Result     string `json:"result"`
}

type Commands struct {
	Observation
	Entries []Command `json:"entries,omitempty"`
}

type Route struct {
	Observation
	Configured netip.Addr `json:"configured,omitzero"`
	Connected  netip.Addr `json:"connected,omitzero"`
}

type Discovery struct {
	Observation
	Datagrams *int `json:"datagrams,omitempty"`
}

type Report struct {
	Trial         Trial         `json:"trial"`
	AddressFamily AddressFamily `json:"addressFamily"`
	Candidate     string        `json:"candidate"`
	Version       string        `json:"version"`
	PositionError *int          `json:"positionError"`
	Outputs       []Output      `json:"outputs"`
	Commands      Commands      `json:"commands"`
	Route         Route         `json:"route"`
	Discovery     Discovery     `json:"discovery"`
}

// ReadReport reads the evidence from dir. Malformed evidence is a read error;
// a valid report can describe failed or unavailable observations.
func ReadReport(dir string) (Report, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Report{}, err
	}
	defer root.Close()
	data, err := root.ReadFile("observation.json")
	if err != nil {
		return Report{}, err
	}
	var r Report
	if err := json.Unmarshal(data, &r); err != nil {
		return Report{}, fmt.Errorf("observation.json: %w", err)
	}
	if err := r.readCaptures(root); err != nil {
		return Report{}, fmt.Errorf("observation.json: %w", err)
	}
	return r, nil
}

func (r *Report) readCaptures(root *os.Root) error {
	if !r.Trial.valid() {
		return fmt.Errorf("unknown trial %q", r.Trial)
	}
	if _, ok := TrialPeers(r.AddressFamily); !ok {
		return fmt.Errorf("unknown address family %q", r.AddressFamily)
	}
	if strings.TrimSpace(r.Candidate) == "" || strings.TrimSpace(r.Version) == "" {
		return fmt.Errorf("candidate and version are required")
	}
	if r.PositionError == nil || *r.PositionError < 0 {
		return fmt.Errorf("positionError must be a non-negative frame count")
	}
	for _, section := range []struct {
		name string
		obs  Observation
	}{
		{"commands", r.Commands.Observation},
		{"route", r.Route.Observation},
		{"discovery", r.Discovery.Observation},
	} {
		if err := section.obs.validate(); err != nil {
			return fmt.Errorf("%s: %w", section.name, err)
		}
	}
	if r.Discovery.Status == Observed && (r.Discovery.Datagrams == nil || *r.Discovery.Datagrams < 0) {
		return fmt.Errorf("observed discovery requires a non-negative datagram count")
	}
	usedID := make(map[string]bool)
	usedFile := make(map[string]bool)
	for i := range r.Outputs {
		o := &r.Outputs[i]
		if err := o.Observation.validate(); err != nil {
			return fmt.Errorf("output %d: %w", i, err)
		}
		if strings.TrimSpace(o.ID) == "" || usedID[o.ID] {
			return fmt.Errorf("output %d requires a unique id", i)
		}
		usedID[o.ID] = true
		if o.Status == Unavailable {
			continue
		}
		if strings.TrimSpace(o.Boundary) == "" {
			return fmt.Errorf("output %q requires a capture boundary", o.ID)
		}
		if !filepath.IsLocal(o.PCM) || filepath.Base(o.PCM) != o.PCM || o.PCM == "observation.json" || usedFile[o.PCM] {
			return fmt.Errorf("output %q requires a distinct PCM filename in the report directory", o.ID)
		}
		data, err := root.ReadFile(o.PCM)
		if err != nil {
			return fmt.Errorf("output %q PCM: %w", o.ID, err)
		}
		usedFile[o.PCM] = true
		o.data = data
	}
	return nil
}
