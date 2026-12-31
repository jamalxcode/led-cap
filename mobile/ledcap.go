// Package ledcap is the Go core of the Android app, bound with gomobile.
// The Android side does Bluetooth I/O and draws text with Android's own fonts
// (emoji, every script); everything else — protocol, uploads, pictures — is here,
// shared with the Mac app.
package ledcap

import (
	"bytes"
	"errors"
	"image/png"

	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
	"github.com/jamalxcode/led-cap/session"
)

// Writer performs one GATT write to characteristic FFF1. Throw (return an error)
// when the write fails or the requested write type isn't supported.
type Writer interface {
	WriteChunk(b []byte, withResponse bool) error
}

// Logger receives the packet log.
type Logger interface {
	Log(line string)
}

// Progress is told how many upload packets are done.
type Progress interface {
	Progress(done, total int)
}

// Cap is a connected cap.
type Cap struct {
	name string
	s    *session.Session
}

// NewCap starts a session. chunkSize is MTU - 3.
func NewCap(name string, w Writer, chunkSize int) *Cap {
	return &Cap{name: name, s: session.New(w, session.DialectFor(name), chunkSize)}
}

// SetLogger sets the packet log.
func (c *Cap) SetLogger(l Logger) {
	if l == nil {
		c.s.Log = nil
		return
	}
	c.s.Log = l.Log
}

// OnNotify must get every notification from FFF1.
func (c *Cap) OnNotify(b []byte) { c.s.OnNotify(b) }

// Dialect is "iled" or "coolledx".
func (c *Cap) Dialect() string { return string(c.s.Dialect()) }

// SetDialect sets "iled", "coolledx" or "auto" (from the name).
func (c *Cap) SetDialect(d string) {
	switch d {
	case "iled":
		c.s.SetDialect(session.DialectILed)
	case "coolledx":
		c.s.SetDialect(session.DialectCoolLEDX)
	default:
		c.s.SetDialect(session.DialectFor(c.name))
	}
}

// Brightness 0..255.
func (c *Cap) Brightness(v int) error { return c.s.Brightness(clamp(v)) }

// Power switches the screen.
func (c *Cap) Power(on bool) error { return c.s.Power(on) }

// Speed 0..255 (iLed caps take it with the next send).
func (c *Cap) Speed(v int) error { return c.s.Speed(clamp(v)) }

func clamp(v int) byte { return byte(min(max(v, 0), 255)) }

func mode(name string) protocol.Mode {
	if m, ok := protocol.Modes[name]; ok {
		return m
	}
	return protocol.ModeLeft
}

func progressFn(p Progress) func(int, int) {
	if p == nil {
		return nil
	}
	return p.Progress
}

// SendText shows rendered text. mode: static left right up down snow picture laser.
func (c *Cap) SendText(img *Image, textLen int, modeName string, panelW, speed int, p Progress) error {
	if img == nil {
		return errors.New("nothing to send")
	}
	return c.s.SendFrame(img.f, textLen, mode(modeName), panelW, clamp(speed), progressFn(p))
}

// SendPicture shows a picture or animation.
func (c *Cap) SendPicture(pic *Picture, modeName string, speed int, p Progress) error {
	if pic == nil || len(pic.frames) == 0 {
		return errors.New("choose a picture first")
	}
	return c.s.SendPicture(pic.frames, pic.delays, mode(modeName), clamp(speed), progressFn(p))
}

// Panel is what a cap advertises about itself.
type Panel struct {
	Height, Width, ColorMode int
}

// ParsePanel reads panel info from advertisement manufacturer data (nil if absent).
func ParsePanel(data []byte) *Panel {
	info, ok := protocol.ParseManufacturerData(data)
	if !ok || info.Height < 8 || info.Height%8 != 0 || info.Width < 8 {
		return nil
	}
	return &Panel{Height: info.Height, Width: info.Width, ColorMode: info.ColorMode}
}

// Image is rendered text.
type Image struct{ f protocol.Frame444 }

// TextFromRGBA makes LEDs from an RGBA bitmap of text drawn by Android (h = panel height).
func TextFromRGBA(rgba []byte, w, h int) (*Image, error) {
	if w <= 0 || h <= 0 || len(rgba) < w*h*4 {
		return nil, errors.New("bad bitmap size")
	}
	return &Image{render.FrameFromRGBA(rgba, w, h)}, nil
}

// Width in LEDs.
func (i *Image) Width() int { return i.f.W }

// PreviewPNG draws the LEDs, 8 px each.
func (i *Image) PreviewPNG() []byte { return pngOf(i.f) }

// Picture is a scaled still picture or animation.
type Picture struct {
	frames []protocol.Frame444
	delays []int
}

// Fit modes for LoadPicture.
const (
	FitContain = int(render.FitContain)
	FitCover   = int(render.FitCover)
	FitHeight  = int(render.FitHeight)
)

// LoadPicture decodes PNG, JPEG or GIF bytes and scales them to the panel.
func LoadPicture(data []byte, height, width, fit int) (*Picture, error) {
	if height < 8 || height%8 != 0 || width < 8 {
		return nil, errors.New("panel height must be 8, 16, 24… and width at least 8")
	}
	pic, err := render.DecodePicture(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return &Picture{frames: pic.Render(height, width, render.Fit(fit), 512), delays: pic.Delays}, nil
}

// Frames is the number of frames (1 for a still picture).
func (p *Picture) Frames() int { return len(p.frames) }

// Width in LEDs.
func (p *Picture) Width() int { return p.frames[0].W }

// Delay of frame i in ms.
func (p *Picture) Delay(i int) int { return p.delays[i] }

// PreviewPNG draws frame i as LEDs.
func (p *Picture) PreviewPNG(i int) []byte { return pngOf(p.frames[i]) }

func pngOf(f protocol.Frame444) []byte {
	var b bytes.Buffer
	png.Encode(&b, render.LEDPreview(f, 8))
	return b.Bytes()
}

// --- party shows ---

// PartyCount is the number of ready-made party shows.
func PartyCount() int { return len(party.Presets) }

// PartyID of show i.
func PartyID(i int) string { return party.Presets[i].ID }

// PartyIcon of show i: an emoji for its button.
func PartyIcon(i int) string { return party.Presets[i].Icon }

// PartyTitle of show i, for its button.
func PartyTitle(i int) string { return party.Presets[i].Title }

// PartyOccasions is how many occasions there are; each show belongs to one.
func PartyOccasions() int { return len(party.Occasions) }

// PartyOccasionName is the name of occasion i.
func PartyOccasionName(i int) string { return party.Occasions[i] }

// PartyOccasion of show i.
func PartyOccasion(i int) int { return int(party.Presets[i].Occasion) }

// PartyIsBanner reports whether show i is a scrolling message (uses name and age).
func PartyIsBanner(i int) bool { return party.Presets[i].Banner }

// Show is a built party show.
type Show struct {
	s      party.Show
	panelW int
	prev   []protocol.Frame444
	delays []int
}

// BuildParty builds show id for the panel, personalised with name and age (both optional).
func BuildParty(id, name, age string, height, width int) (*Show, error) {
	s, err := party.Build(id, party.Params{Name: name, Age: age, W: width, H: height})
	if err != nil {
		return nil, err
	}
	f, d := s.Preview(width)
	return &Show{s: s, panelW: width, prev: f, delays: d}, nil
}

// PreviewFrames is the number of preview frames (banners are previewed scrolling).
func (s *Show) PreviewFrames() int { return len(s.prev) }

// PreviewDelay of preview frame i in ms.
func (s *Show) PreviewDelay(i int) int { return s.delays[i] }

// PreviewPNG draws preview frame i as LEDs.
func (s *Show) PreviewPNG(i int) []byte { return pngOf(s.prev[i]) }

// SendShow puts a party show on the cap.
func (c *Cap) SendShow(s *Show, speed int, p Progress) error {
	if s == nil {
		return errors.New("no show")
	}
	return s.s.Send(c.s, s.panelW, clamp(speed), progressFn(p))
}
