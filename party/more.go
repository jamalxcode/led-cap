package party

import (
	"math"
)

var (
	rocketArt = sprite{
		"....WWW.....",
		"LL.WWWWWW...",
		"LLWWWCCWWWR.",
		"..WWWCCWWWRR",
		"LLWWWWWWWWR.",
		"LL.WWWWWW...",
		"....WWW.....",
	}
	noteArt = sprite{
		"..XXXXX",
		"..XXXXX",
		"..X...X",
		"..X...X",
		"..X...X",
		"XXX.XXX",
		"XXX.XXX",
	}
)

// line draws a straight line of s×s blocks.
func (c *canvas) line(x0, y0, x1, y1, s int, col rgb) {
	n := max(abs(x1-x0), abs(y1-y0), 1)
	for i := 0; i <= n; i++ {
		c.block(x0+(x1-x0)*i/n, y0+(y1-y0)*i/n, s, col)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// disc fills a circle; ring draws just its edge.
func (c *canvas) disc(cx, cy, r float64, col rgb) {
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			if dx*dx+dy*dy <= r*r {
				c.set(x, y, col)
			}
		}
	}
}

func (c *canvas) ring(cx, cy, r float64, col rgb) {
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			if d := math.Sqrt(dx*dx + dy*dy); d <= r+0.5 && d >= r-0.5 {
				c.set(x, y, col)
			}
		}
	}
}

// pieces is a burst of bits flying out from x, y and falling.
type pieces struct {
	x, y   float64
	vx, vy []float64
	cols   []rgb
}

func newPieces(x, y float64, n int, speed float64, seed rng) pieces {
	r := seed
	p := pieces{x: x, y: y}
	for i := 0; i < n; i++ {
		ang := float64(r.n(360)) * math.Pi / 180
		v := speed * (0.4 + float64(r.n(60))/100)
		p.vx = append(p.vx, v*math.Cos(ang))
		p.vy = append(p.vy, v*math.Sin(ang)-speed*0.5)
		p.cols = append(p.cols, bright[r.n(len(bright))])
	}
	return p
}

func (p pieces) draw(c *canvas, t, sc int) {
	ft := float64(t)
	for i := range p.vx {
		x := p.x + p.vx[i]*ft
		y := p.y + p.vy[i]*ft + 0.12*ft*ft*float64(sc)
		c.block(int(x), int(y), sc, p.cols[i])
	}
}
