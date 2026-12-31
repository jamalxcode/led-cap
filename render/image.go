package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	_ "image/jpeg" // register decoders
	_ "image/png"
	"io"
	"os"

	xdraw "golang.org/x/image/draw"

	"github.com/jamalxcode/led-cap/protocol"
)

// Fit says how a picture is placed on the panel.
type Fit int

const (
	FitContain Fit = iota // whole picture visible, black bars
	FitCover              // fill the panel, crop the overflow
	FitHeight             // fill the height; a wide picture stays wide (for scrolling)
)

// MaxFrames is how many GIF frames are kept (the cap's program memory is small).
const MaxFrames = 32

// Picture is a decoded still image or animation.
type Picture struct {
	Frames []image.Image
	Delays []int // milliseconds per frame
}

// LoadPicture reads a PNG, JPEG or GIF file. Animated GIFs keep their frames.
func LoadPicture(path string) (*Picture, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return DecodePicture(f)
}

// DecodePicture decodes from a reader.
func DecodePicture(r io.ReadSeeker) (*Picture, error) {
	if cfg, _, err := image.DecodeConfig(r); err == nil && cfg.Width*cfg.Height > maxPixels {
		return nil, fmt.Errorf("the picture is too large (%d×%d)", cfg.Width, cfg.Height)
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	if g, err := gif.DecodeAll(r); err == nil && len(g.Image) > 1 {
		return fromGIF(g), nil
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(r)
	if err != nil {
		return nil, fmt.Errorf("not a PNG, JPEG or GIF picture: %w", err)
	}
	return &Picture{Frames: []image.Image{img}, Delays: []int{0}}, nil
}

// maxPixels keeps one picture from using up a phone's memory.
const maxPixels = 120_000_000

// fromGIF composites GIF frames (which may be partial) into full frames.
func fromGIF(g *gif.GIF) *Picture {
	bounds := image.Rect(0, 0, g.Config.Width, g.Config.Height)
	if bounds.Empty() {
		bounds = g.Image[0].Bounds()
	}
	canvas := image.NewRGBA(bounds)
	p := &Picture{}
	n, kept := len(g.Image), min(len(g.Image), MaxFrames)
	for i, fr := range g.Image {
		var saved *image.RGBA
		disposal := byte(0)
		if i < len(g.Disposal) {
			disposal = g.Disposal[i]
		}
		if disposal == gif.DisposalPrevious {
			saved = clone(canvas)
		}
		draw.Draw(canvas, fr.Bounds(), fr, fr.Bounds().Min, draw.Over)
		// Only the frames that limitFrames keeps are copied: a long GIF would fill the memory.
		var full image.Image
		if k := (i*kept + n - 1) / n; k*n/kept == i {
			full = clone(canvas)
		}
		p.Frames = append(p.Frames, full)
		d := 100
		if i < len(g.Delay) && g.Delay[i] > 1 {
			d = g.Delay[i] * 10
		}
		p.Delays = append(p.Delays, d)
		switch disposal {
		case gif.DisposalBackground:
			draw.Draw(canvas, fr.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			canvas = saved
		}
	}
	p.limitFrames(MaxFrames)
	return p
}

func clone(m *image.RGBA) *image.RGBA {
	c := image.NewRGBA(m.Bounds())
	copy(c.Pix, m.Pix)
	return c
}

// limitFrames keeps at most n frames by dropping evenly, adding the
// dropped frames' time to the ones kept so the speed stays the same.
func (p *Picture) limitFrames(n int) {
	if len(p.Frames) <= n {
		return
	}
	var frames []image.Image
	var delays []int
	for k := 0; k < n; k++ {
		from, to := k*len(p.Frames)/n, (k+1)*len(p.Frames)/n
		d := 0
		for i := from; i < to; i++ {
			d += p.Delays[i]
		}
		frames = append(frames, p.Frames[from])
		delays = append(delays, d)
	}
	p.Frames, p.Delays = frames, delays
}

// Animated reports whether the picture has more than one frame.
func (p *Picture) Animated() bool { return len(p.Frames) > 1 }

// Render scales every frame to the panel. maxW limits FitHeight width.
func (p *Picture) Render(h, panelW int, fit Fit, maxW int) []protocol.Frame444 {
	out := make([]protocol.Frame444, 0, len(p.Frames))
	for _, img := range p.Frames {
		out = append(out, scale(img, h, panelW, fit, maxW))
	}
	return out
}

func scale(src image.Image, h, panelW int, fit Fit, maxW int) protocol.Frame444 {
	sb := src.Bounds()
	sw, sh := float64(sb.Dx()), float64(sb.Dy())
	cw, ch := panelW, h
	var dw, dh int
	switch fit {
	case FitCover:
		s := max(float64(panelW)/sw, float64(h)/sh)
		dw, dh = int(sw*s+0.5), int(sh*s+0.5)
	case FitHeight:
		s := float64(h) / sh
		dw, dh = int(sw*s+0.5), h
		if maxW > 0 && dw > maxW {
			dw = maxW
		}
		cw = max(dw, panelW)
	default:
		s := min(float64(panelW)/sw, float64(h)/sh)
		dw, dh = int(sw*s+0.5), int(sh*s+0.5)
	}
	dw, dh = max(dw, 1), max(dh, 1)
	dst := image.NewRGBA(image.Rect(0, 0, cw, ch))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	x0, y0 := (cw-dw)/2, (ch-dh)/2
	xdraw.CatmullRom.Scale(dst, image.Rect(x0, y0, x0+dw, y0+dh), src, sb, draw.Over, nil)

	f := protocol.Frame444{W: cw, H: ch, Px: make([]protocol.RGB, cw*ch)}
	for y := 0; y < ch; y++ {
		for x := 0; x < cw; x++ {
			c := dst.RGBAAt(x, y)
			f.Px[y*cw+x] = protocol.RGB{c.R, c.G, c.B}
		}
	}
	return f
}
