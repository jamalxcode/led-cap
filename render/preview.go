package render

import (
	"image"
	"image/color"

	"github.com/jamalxcode/led-cap/protocol"
)

// LEDPreview draws a frame as round LEDs, s pixels each, in the colours the cap can show.
func LEDPreview(f protocol.Frame444, s int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, f.W*s, f.H*s))
	off := color.RGBA{24, 24, 24, 255}
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			c := f.Px[y*f.W+x]
			r, g, b := protocol.RGB444(c[0])*17, protocol.RGB444(c[1])*17, protocol.RGB444(c[2])*17
			col := color.RGBA{r, g, b, 255}
			if r|g|b == 0 {
				col = off
			}
			for dy := 1; dy < s-1; dy++ {
				for dx := 1; dx < s-1; dx++ {
					if (dx*2-s+1)*(dx*2-s+1)+(dy*2-s+1)*(dy*2-s+1) <= (s-2)*(s-2) {
						img.SetRGBA(x*s+dx, y*s+dy, col)
					}
				}
			}
		}
	}
	return img
}
