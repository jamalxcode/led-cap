// Command ledcap controls a CoolLED-family LED cap over Bluetooth, fully offline.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jamalxcode/led-cap/ble"
	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
)

const usage = `ledcap — offline controller for CoolLED1248-style LED caps

Usage:
  ledcap scan                          list caps nearby (name, panel size)
  ledcap send [flags] "TEXT"           show text
  ledcap preview [flags] "TEXT"        draw the text in the terminal, no Bluetooth
  ledcap bright 0-255                  brightness
  ledcap speed 0-255                   scroll speed
  ledcap mode static|left|right|up|down|snow|picture|laser
  ledcap on | off                      screen on/off
  ledcap raw "08 80"                   send a raw command (gets framed)
  ledcap serve [-addr 127.0.0.1:8737]  local web UI (this computer only)

Common flags:
  -name CoolLEDX   cap name or prefix (default: first CoolLED*/iLed* found)
  -v               log every packet
Send/preview flags:
  -color white     red green blue yellow cyan magenta white rainbow
  -mode left       effect after upload
  -height 0 -width 0   panel size (0 = read from the cap, else 16x32)
  -thin            regular instead of bold font
  -size 0          font size in pixels (0 = fit height)
`

type opts struct {
	name          string
	verbose       bool
	color, mode   string
	height, width int
	thin          bool
	size          float64
	addr          string
}

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	fs.Usage = func() { fmt.Print(usage) }
	var o opts
	fs.StringVar(&o.name, "name", "", "")
	fs.BoolVar(&o.verbose, "v", false, "")
	fs.StringVar(&o.color, "color", "white", "")
	fs.StringVar(&o.mode, "mode", "left", "")
	fs.IntVar(&o.height, "height", 0, "")
	fs.IntVar(&o.width, "width", 0, "")
	fs.BoolVar(&o.thin, "thin", false, "")
	fs.Float64Var(&o.size, "size", 0, "")
	fs.StringVar(&o.addr, "addr", "127.0.0.1:8737", "")
	fs.Parse(os.Args[2:])
	args := fs.Args()
	arg := strings.Join(args, " ")

	if err := run(cmd, arg, o); err != nil {
		log.Fatal("error: ", err)
	}
}

func run(cmd, arg string, o opts) error {
	switch cmd {
	case "scan":
		devs, err := ble.Scan(6*time.Second, o.name, false)
		if err != nil {
			return err
		}
		if len(devs) == 0 {
			fmt.Println("No caps found. Switch it on and close the phone app.")
		}
		for _, d := range devs {
			info := "panel size unknown"
			if d.HasInfo {
				info = fmt.Sprintf("%dx%d, colour mode %d, firmware %d", d.Panel.Width, d.Panel.Height, d.Panel.ColorMode, d.Panel.Firmware)
			}
			fmt.Printf("%-12s %s  rssi %d  %s\n", d.Name, d.Address, d.RSSI, info)
		}
		return nil

	case "preview":
		h, w := panelSize(o, nil)
		g, err := renderText(arg, o, h, w)
		if err != nil {
			return err
		}
		fmt.Print(render.ASCII(g))
		return nil

	case "serve":
		return serve(o)

	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	}

	frame, err := simpleFrame(cmd, arg)
	if err != nil {
		return err
	}

	c, err := ble.Connect(o.name, 10*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	c.Verbose = o.verbose
	log.Printf("connected to %s", c.Name)

	if cmd == "send" {
		h, w := panelSize(o, c)
		g, err := renderText(arg, o, h, w)
		if err != nil {
			return err
		}
		mode, ok := protocol.Modes[o.mode]
		if !ok {
			return fmt.Errorf("unknown mode %q", o.mode)
		}
		err = c.SendText(len([]rune(arg)), g, mode, func(i, n int) { fmt.Fprintf(os.Stderr, "\rsending %d/%d", i, n) })
		fmt.Fprintln(os.Stderr)
		return err
	}
	return c.Write(frame, false)
}

// simpleFrame builds the packet for one-shot commands (nil for send).
func simpleFrame(cmd, arg string) ([]byte, error) {
	num := func() (byte, error) {
		n, err := strconv.Atoi(arg)
		if err != nil || n < 0 || n > 255 {
			return 0, fmt.Errorf("%s needs a number 0-255", cmd)
		}
		return byte(n), nil
	}
	switch cmd {
	case "send":
		if strings.TrimSpace(arg) == "" {
			return nil, fmt.Errorf("send needs text")
		}
		return nil, nil
	case "bright", "brightness":
		n, err := num()
		return protocol.Brightness(n), err
	case "speed":
		n, err := num()
		return protocol.Speed(n), err
	case "mode":
		m, ok := protocol.Modes[arg]
		if !ok {
			return nil, fmt.Errorf("unknown mode %q", arg)
		}
		return protocol.SetMode(m), nil
	case "on":
		return protocol.Power(true), nil
	case "off":
		return protocol.Power(false), nil
	case "raw":
		var raw []byte
		for _, f := range strings.Fields(strings.ReplaceAll(arg, ",", " ")) {
			b, err := strconv.ParseUint(strings.TrimPrefix(f, "0x"), 16, 8)
			if err != nil {
				return nil, fmt.Errorf("bad hex %q", f)
			}
			raw = append(raw, byte(b))
		}
		if len(raw) == 0 {
			return nil, fmt.Errorf("raw needs hex bytes")
		}
		return protocol.Frame(raw), nil
	}
	return nil, fmt.Errorf("unknown command %q (try: ledcap help)", cmd)
}

func panelSize(o opts, c *ble.Cap) (h, w int) {
	h, w = 16, 32
	if c != nil && c.HasInfo && c.Panel.Height >= 8 && c.Panel.Height%8 == 0 {
		h, w = c.Panel.Height, c.Panel.Width
	}
	if o.height > 0 {
		h = o.height
	}
	if o.width > 0 {
		w = o.width
	}
	return
}

func renderText(s string, o opts, h, w int) (*protocol.Grid, error) {
	return render.Text(s, render.Options{Height: h, MinWidth: w, Color: o.color, Bold: !o.thin, Size: o.size})
}
