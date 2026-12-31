package party

import (
	"slices"

	"github.com/jamalxcode/led-cap/protocol"
)

// Group is one of the buttons above the list of shows.
type Group struct {
	Name string
	IDs  []string
}

// Groups sort the shows, so nobody has to look through all of them. Every
// show is in exactly one group.
var Groups = []Group{
	{"Countdown", []string{"nycountdown", "nyflip", "nyball", "nyclock", "nydigital", "nyhourglass", "nycalendar", "nyloading", "nyslot"}},
	{"Fireworks", []string{"nyfireworks", "nyskyline", "nyconfetti", "nysparkler", "nyshooting", "nylanterns", "nyrocket"}},
	{newYear, []string{"nygold", "nyneon", "nyballoons", "nybounce", "nypixels", "nysnow", "nywave", "nydj", "nytow", "nygift", "nytrain", "nymatrix"}},
	{"Fun", []string{"nytoast", "nycork", "nyfizz", "nydisco", "nydancers", "nyblower", "nysunrise", "nycoins", "nyclover", "nytunnel", "nypulse", "nyhearts"}},
	{"Messages", []string{"nyhappy", "nyname", "nybye", "nycheers", "nymyyear", "nylanguages", "nyresolution", "nyupdate", "nykiss", "nyrock"}},
}

// Best are the shows to try first.
var Best = []string{"nyfireworks", "nyball", "nycountdown", "nyskyline", "nytoast", "nyhappy"}

// UsesName reports whether the show has a place for a name.
func UsesName(id string) bool { return id == "nyname" || id == "nymyyear" }

// Pick returns the shows with these IDs in this order, the favourites first.
func Pick(ids, favs []string) []Preset {
	var first, rest []Preset
	for _, id := range ids {
		i := slices.IndexFunc(Presets, func(p Preset) bool { return p.ID == id })
		switch {
		case i < 0:
		case slices.Contains(favs, id):
			first = append(first, Presets[i])
		default:
			rest = append(rest, Presets[i])
		}
	}
	return append(first, rest...)
}

// ClipDelay is the time between the pictures of a Clip, in ms.
const ClipDelay = 150

// Clip is a short, moving picture of the show for a list: a few moments
// from what makes an animation special, or a message scrolling by in bigger steps.
func (s Show) Clip(panelW int) []protocol.Frame444 {
	if panelW*s.Frames[0].H > 4096 { // big panels would need too much memory
		return []protocol.Frame444{s.Thumb(panelW)}
	}
	if s.Scrolls() {
		f := s.Frames[0]
		step := max(3, f.W/40)
		var out []protocol.Frame444
		for x := 0; x < f.W && len(out) < 40; x += step {
			out = append(out, f.Crop(x, panelW))
		}
		return out
	}
	all, _ := s.Preview(panelW)
	all = all[:max(1, len(all)*7/10)] // most shows end with the same 2027
	n := min(len(all), 20)
	out := make([]protocol.Frame444, n)
	for i := range out {
		out[i] = all[i*len(all)/n]
	}
	return out
}

// Blank is a dark screen.
func Blank(w, h int) Show {
	return Show{Frames: []protocol.Frame444{newCanvas(w, h).frame()}, Delays: []int{100}, Mode: protocol.ModeStatic}
}
