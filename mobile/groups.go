package ledcap

import (
	"strings"

	"github.com/jamalxcode/led-cap/party"
)

// PartyGroups are the names of the show groups, separated by commas.
func PartyGroups() string {
	var l []string
	for _, g := range party.Groups {
		l = append(l, g.Name)
	}
	return strings.Join(l, ",")
}

// PartyGroup is the IDs of the shows in group i, separated by commas; -1 is
// the best ones.
func PartyGroup(i int) string {
	if i < 0 || i >= len(party.Groups) {
		return strings.Join(party.Best, ",")
	}
	return strings.Join(party.Groups[i].IDs, ",")
}

// PartyUsesName reports whether show id has a place for a name.
func PartyUsesName(id string) bool { return party.UsesName(id) }

// PartyClip is a short moving picture of show i for a list.
func PartyClip(i, height, width int) (*Show, error) {
	s, err := party.Build(party.Presets[i].ID, party.Params{W: width, H: height})
	if err != nil {
		return nil, err
	}
	f := s.Clip(width)
	d := make([]int, len(f))
	for i := range d {
		d[i] = party.ClipDelay
	}
	return &Show{s: s, panelW: width, prev: f, delays: d}, nil
}

// BlankShow is a dark screen, for Stop.
func BlankShow(height, width int) *Show {
	s := party.Blank(width, height)
	return &Show{s: s, panelW: width, prev: s.Frames, delays: s.Delays}
}
