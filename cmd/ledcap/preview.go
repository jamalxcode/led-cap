package main

import (
	"image"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"github.com/jamalxcode/led-cap/party"
	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
)

// ledPlayer shows LED frames on screen, animated if there are several.
// Use it on the UI goroutine only.
type ledPlayer struct {
	img   *canvas.Image
	quit  chan struct{}
	scale int  // screen points per LED
	whole bool // start at the first frame, however long the show is
}

func newLEDPlayer() *ledPlayer {
	img := canvas.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	img.FillMode = canvas.ImageFillOriginal
	img.ScaleMode = canvas.ImageScalePixels
	return &ledPlayer{img: img, scale: 8}
}

func (p *ledPlayer) set(f protocol.Frame444) {
	p.img.Image = render.LEDPreview(f, p.scale)
	p.img.SetMinSize(fyne.NewSize(float32(f.W*p.scale), float32(f.H*p.scale)))
	p.img.Refresh()
}

func (p *ledPlayer) play(frames []protocol.Frame444, delays []int) {
	if p.quit != nil {
		close(p.quit)
		p.quit = nil
	}
	if len(frames) == 0 {
		return
	}
	first := 0
	if len(frames) > 60 && !p.whole {
		first = len(frames) / 3 // a scroll starts empty; begin where there's something to see
	}
	p.set(frames[first])
	if len(frames) < 2 {
		return
	}
	quit := make(chan struct{})
	p.quit = quit
	go func() {
		for i := first; ; i = (i + 1) % len(frames) {
			select {
			case <-quit:
				return
			case <-time.After(time.Duration(max(delays[i], 20)) * time.Millisecond):
			}
			f := frames[(i+1)%len(frames)]
			fyne.DoAndWait(func() { // waits, so a busy UI isn't flooded with frames
				if p.quit == quit {
					p.set(f)
				}
			})
		}
	}()
}

// messageShow makes rendered text a show with an effect.
func messageShow(f protocol.Frame444, effect string, w int) party.Show {
	m, ok := protocol.Modes[effect]
	if !ok {
		m = protocol.ModeLeft
	}
	if m == protocol.ModeStatic {
		f = f.Crop((f.W-w)/2, w)
	}
	return party.Show{Frames: []protocol.Frame444{f}, Delays: []int{0}, Mode: m}
}
