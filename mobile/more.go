package ledcap

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jamalxcode/led-cap/art"
	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
	"github.com/jamalxcode/led-cap/session"
	"github.com/jamalxcode/led-cap/stage"
)

// Effects lists the effect keys a dialect ("iled" or "coolledx") supports, comma separated.
func Effects(dialect string) string {
	var out []string
	for _, m := range session.Effects(session.Dialect(dialect)) {
		for k, v := range protocol.Modes {
			if v == m {
				out = append(out, k)
				break
			}
		}
	}
	return strings.Join(out, ",")
}

// DialectFor guesses "iled" or "coolledx" from a cap's name.
func DialectFor(name string) string { return string(session.DialectFor(name)) }

// Abort fails anything waiting for the cap; call it when the connection is lost.
func (c *Cap) Abort() { c.s.Abort() }

// DeadListener hears, on any thread, that the cap stopped answering although
// Bluetooth may still look connected. Drop the connection and reconnect.
type DeadListener interface {
	OnDead(why string)
}

// SetDeadListener must be called before the first send.
func (c *Cap) SetDeadListener(l DeadListener) {
	c.s.OnDead = func(err error) { l.OnDead(err.Error()) }
}

// rgba is a frame as RGBA bytes, in the colours the cap can show.
func rgba(f protocol.Frame444) []byte {
	b := make([]byte, 0, len(f.Px)*4)
	for _, c := range f.Px {
		b = append(b, protocol.RGB444(c[0])*17, protocol.RGB444(c[1])*17, protocol.RGB444(c[2])*17, 255)
	}
	return b
}

// TextFromColors is TextFromRGBA for text in custom colours: colors is a
// comma-separated list of the #RRGGBB colours used, so edges stay crisp.
func TextFromColors(px []byte, w, h int, colors string) (*Image, error) {
	if w <= 0 || h <= 0 || len(px) < w*h*4 {
		return nil, errors.New("bad bitmap size")
	}
	var cols []protocol.RGB
	for _, s := range strings.Split(colors, ",") {
		if c, _, err := render.ParseColor(s); err == nil {
			cols = append(cols, c)
		}
	}
	return &Image{render.FrameFromRGBA(px, w, h, render.CustomColors(cols)...)}, nil
}

// Show makes the text a show with an effect, for previews and playlists.
func (i *Image) Show(modeName string, panelW int) *Show {
	s := party.Show{Frames: []protocol.Frame444{i.f}, Delays: []int{0}, Mode: mode(modeName)}
	if s.Mode == protocol.ModeStatic {
		s.Frames[0] = i.f.Crop((i.f.W-panelW)/2, panelW)
	}
	return newShow(s, panelW)
}

func newShow(s party.Show, panelW int) *Show {
	f, d := s.Preview(panelW)
	return &Show{s: s, panelW: panelW, prev: f, delays: d}
}

// PreviewPixels is preview frame i as RGBA bytes, one pixel per LED, panel width wide.
func (s *Show) PreviewPixels(i int) []byte { return rgba(s.prev[i]) }

// PreviewWidth and PreviewHeight are the preview size in LEDs.
func (s *Show) PreviewWidth() int  { return s.prev[0].W }
func (s *Show) PreviewHeight() int { return s.prev[0].H }

// Pixels is picture frame i as RGBA bytes, one pixel per LED.
func (p *Picture) Pixels(i int) []byte { return rgba(p.frames[i]) }

// PartyThumb is a small picture of show i as RGBA bytes, one pixel per LED.
func PartyThumb(i, height, width int) []byte {
	s, err := party.Build(party.Presets[i].ID, party.Params{W: width, H: height})
	if err != nil {
		return make([]byte, width*height*4)
	}
	return rgba(s.Thumb(width))
}

// PartyFind searches show titles; it returns their indices, comma separated.
func PartyFind(query string) string {
	at := map[string]int{}
	for i, p := range party.Presets {
		at[p.ID] = i
	}
	var out []string
	for _, p := range party.Find(query) {
		out = append(out, strconv.Itoa(at[p.ID]))
	}
	return strings.Join(out, ",")
}

// PartyIndex is the index of a show id, or -1.
func PartyIndex(id string) int {
	for i, p := range party.Presets {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// --- playlist and countdown ---

// StageListener hears about changes, on any thread.
type StageListener interface {
	OnStage()
}

// Tracks is a list of shows for a playlist.
type Tracks struct{ t []stage.Track }

// NewTracks starts an empty list.
func NewTracks() *Tracks { return &Tracks{} }

// Add appends a show.
func (t *Tracks) Add(title string, s *Show, speed int) {
	if s != nil {
		t.t = append(t.t, stage.Track{Title: title, Show: s.s, PanelW: s.panelW, Speed: clamp(speed)})
	}
}

// Size is the number of shows.
func (t *Tracks) Size() int { return len(t.t) }

// Stage plays playlists and countdowns on whichever cap is connected.
type Stage struct{ s *stage.Stage }

// NewStage makes the one stage the app needs.
func NewStage(l StageListener) *Stage {
	return &Stage{stage.New(func(stage.State) {
		if l != nil {
			l.OnStage()
		}
	})}
}

// SetCap gives it a connected cap.
func (s *Stage) SetCap(c *Cap) {
	if c == nil {
		s.s.SetCap(nil)
		return
	}
	s.s.SetCap(stage.ForSession(c.s))
}

// ClearCap says the cap is gone.
func (s *Stage) ClearCap() { s.s.SetCap(nil) }

// Play starts a playlist.
func (s *Stage) Play(t *Tracks, seconds int, shuffle bool) error {
	if t == nil {
		return errors.New("the playlist is empty")
	}
	return s.s.Play(t.t, time.Duration(seconds)*time.Second, shuffle)
}

// Stop ends the playlist.
func (s *Stage) Stop() { s.s.Stop() }

// Next skips ahead.
func (s *Stage) Next() { s.s.Next() }

// Arm starts a countdown to a moment (Unix milliseconds); then holds one show for afterwards.
func (s *Stage) Arm(atMillis int64, height, width int, then *Tracks) error {
	if then == nil || len(then.t) == 0 {
		return errors.New("choose a show for afterwards")
	}
	at := time.UnixMilli(atMillis)
	return s.s.Arm(stage.Countdown{At: at, Panel: party.Params{W: width, H: height}, Word: stage.WordFor(at), Then: then.t[0]})
}

// SequenceCount, SequenceTitle, SequenceIcon and SequenceAbout describe the
// two-minute New Year sequences.
func SequenceCount() int         { return len(party.Sequences) }
func SequenceTitle(i int) string { return party.Sequences[i].Title }
func SequenceIcon(i int) string  { return party.Sequences[i].Icon }
func SequenceAbout(i int) string { return party.Sequences[i].About }
func SequenceLeadMillis() int64  { return party.Lead.Milliseconds() }

// PreviewSequence is a short version of sequence i for the screen; -1 is the plain 10…1.
func PreviewSequence(i, height, width int) (*Show, error) {
	p := party.Params{W: width, H: height}
	if height < 8 || height%8 != 0 || width < 8 {
		return nil, errors.New("check the panel size in Settings")
	}
	if i < 0 {
		return newShow(party.ClockCountdown(p, 10, stage.WordFor(stage.NextTime(time.Now(), 0, 0)), false), width), nil
	}
	s, err := party.Sequences[i].Preview(p)
	if err != nil {
		return nil, err
	}
	return newShow(s, width), nil
}

// ArmSequence is Arm for sequence i.
func (s *Stage) ArmSequence(i int, atMillis int64, height, width int, then *Tracks) error {
	if then == nil || len(then.t) == 0 {
		return errors.New("choose a show for afterwards")
	}
	cd, err := stage.Sequence(i, time.UnixMilli(atMillis), party.Params{W: width, H: height}, then.t[0])
	if err != nil {
		return err
	}
	return s.s.Arm(cd)
}

// Warm is the show filling the time until a sequence starts.
func (s *Stage) Warm() string { return s.s.State().Warm }

// Disarm cancels the countdown.
func (s *Stage) Disarm() { s.s.Disarm() }

// Playing, Index, Title, Armed, AtMillis and Note describe the current state.
func (s *Stage) Playing() bool   { return s.s.State().Playing }
func (s *Stage) Index() int      { return s.s.State().Index }
func (s *Stage) Title() string   { return s.s.State().Title }
func (s *Stage) Armed() bool     { return s.s.State().Armed }
func (s *Stage) AtMillis() int64 { return s.s.State().At.UnixMilli() }
func (s *Stage) Note() string    { return s.s.State().Note }
func (s *Stage) Active() bool    { return s.s.Active() }

// --- pixel editor ---

// Drawings is the saved list of drawings.
type Drawings struct{ l []art.Drawing }

// LoadDrawings reads the saved list ("" for none).
func LoadDrawings(json string) *Drawings { return &Drawings{art.ParseList(json)} }

// Save is the text to store.
func (d *Drawings) Save() string { return art.FormatList(d.l) }

// Size is the number of drawings.
func (d *Drawings) Size() int { return len(d.l) }

// Name of drawing i.
func (d *Drawings) Name(i int) string { return d.l[i].Name }

// Find is the index of the drawing with that name, or -1.
func (d *Drawings) Find(name string) int {
	for i, x := range d.l {
		if x.Name == name {
			return i
		}
	}
	return -1
}

// Put saves the editor's drawing under a name, replacing one with the same name.
func (d *Drawings) Put(name string, e *Editor) {
	x := e.e.Drawing()
	x.Name = name
	if i := d.Find(name); i >= 0 {
		d.l[i] = x
		return
	}
	d.l = append([]art.Drawing{x}, d.l...)
}

// Delete removes drawing i.
func (d *Drawings) Delete(i int) { d.l = append(d.l[:i:i], d.l[i+1:]...) }

// Show makes drawing i sendable.
func (d *Drawings) Show(i, height, width int) *Show {
	return newShow(d.l[i].Show(width, height), width)
}

// Edit opens drawing i in a new editor.
func (d *Drawings) Edit(i, height, width int) *Editor {
	return &Editor{art.NewEditor(d.l[i], width, height)}
}

// Editor is the pixel editor. Colours are 0xRRGGBB.
type Editor struct{ e *art.Editor }

// NewEditor starts an empty drawing.
func NewEditor(height, width int) *Editor {
	return &Editor{art.NewEditor(*art.New(width, height), width, height)}
}

func unpack(c int) protocol.RGB { return protocol.RGB{uint8(c >> 16), uint8(c >> 8), uint8(c)} }

// Begin marks the start of a stroke, for Undo.
func (e *Editor) Begin() { e.e.Begin() }

// Line paints from one LED to another.
func (e *Editor) Line(x0, y0, x1, y1, color int) { e.e.Line(x0, y0, x1, y1, unpack(color)) }

// Fill floods an area; call Begin first.
func (e *Editor) Fill(x, y, color int) { e.e.Fill(x, y, unpack(color)) }

// Undo, Clear, Shift, AddFrame, DeleteFrame and Select edit the drawing.
func (e *Editor) Undo() bool       { return e.e.Undo() }
func (e *Editor) Clear()           { e.e.Clear() }
func (e *Editor) Shift(dx, dy int) { e.e.Shift(dx, dy) }
func (e *Editor) AddFrame() error  { return e.e.AddFrame() }
func (e *Editor) DeleteFrame()     { e.e.DeleteFrame() }
func (e *Editor) Select(i int)     { e.e.Select(i) }

// Frames is how many there are, Current the one being edited.
func (e *Editor) Frames() int  { return len(e.e.D.Frames) }
func (e *Editor) Current() int { return e.e.Cur }

// Delay is the ms each frame shows.
func (e *Editor) Delay() int      { return e.e.D.Delay }
func (e *Editor) SetDelay(ms int) { e.e.D.Delay = min(max(ms, 20), 5000) }

// Width and Height in LEDs.
func (e *Editor) Width() int  { return e.e.Frame().W }
func (e *Editor) Height() int { return e.e.Frame().H }

// Pixels is the current frame as RGBA bytes.
func (e *Editor) Pixels() []byte { return rgba(e.e.Frame()) }

// Show makes the drawing sendable.
func (e *Editor) Show(height, width int) *Show {
	return newShow(e.e.Drawing().Show(width, height), width)
}
