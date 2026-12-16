// Command ledcap is a native macOS app that controls a CoolLED-family LED cap
// over Bluetooth. It has no network code: text goes only from this Mac to the cap.
package main

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jamalxcode/led-cap/ble"
	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
)

var colorNames = []string{"white", "red", "green", "blue", "yellow", "cyan", "magenta", "rainbow"}

var modeNames = []string{"Scroll left", "Scroll right", "Scroll up", "Scroll down", "Static", "Snowflake", "Picture", "Laser"}
var modeValues = map[string]protocol.Mode{
	"Scroll left": protocol.ModeLeft, "Scroll right": protocol.ModeRight, "Scroll up": protocol.ModeUp,
	"Scroll down": protocol.ModeDown, "Static": protocol.ModeStatic, "Snowflake": protocol.ModeSnowflake,
	"Picture": protocol.ModePicture, "Laser": protocol.ModeLaser,
}

type ui struct {
	a     fyne.App
	w     fyne.Window
	prefs fyne.Preferences

	mu  sync.Mutex
	cap *ble.Cap

	status      *widget.Label
	connectBtn  *widget.Button
	disconnBtn  *widget.Button
	text        *widget.Entry
	colorSel    *widget.Select
	modeSel     *widget.Select
	thin        *widget.Check
	heightEntry *widget.Entry
	widthEntry  *widget.Entry
	preview     *canvas.Image
	sendBtn     *widget.Button
	progress    *widget.ProgressBar
	msg         *widget.Label
	saved       []string // "colour|text"
	savedList   *widget.List
	needsCap    []fyne.Disableable
	speed       *widget.Slider
	protoSel    *widget.Select
	logView     *widget.Label
	logScroll   *container.Scroll
	logLines    []string
	picture     picture
}

func main() {
	a := app.NewWithID("com.jamalxcode.ledcap")
	u := &ui{a: a, w: a.NewWindow("LED Cap"), prefs: a.Preferences()}
	u.build()
	u.w.Resize(fyne.NewSize(640, 720))
	u.w.SetOnClosed(func() {
		u.mu.Lock()
		if u.cap != nil {
			u.cap.Close()
		}
		u.mu.Unlock()
	})
	u.w.ShowAndRun()
}

func (u *ui) build() {
	// --- connection
	u.status = widget.NewLabel("Not connected. Close the CoolLED1248 phone app, switch the cap on, then Connect.")
	u.status.Wrapping = fyne.TextWrapWord
	u.connectBtn = widget.NewButtonWithIcon("Connect cap", theme.SearchIcon(), u.connect)
	u.connectBtn.Importance = widget.HighImportance
	u.disconnBtn = widget.NewButton("Disconnect", u.disconnect)
	u.disconnBtn.Disable()
	conn := widget.NewCard("Connection", "", container.NewVBox(
		u.status, container.NewHBox(u.connectBtn, u.disconnBtn)))

	// --- message
	u.text = widget.NewEntry()
	u.text.SetPlaceHolder("Type your message…")
	u.text.SetText(u.prefs.StringWithFallback("lastText", "HELLO"))
	u.text.OnChanged = func(string) { u.refreshPreview() }
	u.text.OnSubmitted = func(string) { u.send() }

	u.colorSel = widget.NewSelect(colorNames, func(string) { u.refreshPreview() })
	u.colorSel.SetSelected(u.prefs.StringWithFallback("color", "white"))
	u.modeSel = widget.NewSelect(modeNames, nil)
	u.modeSel.SetSelected(u.prefs.StringWithFallback("mode", "Scroll left"))
	u.thin = widget.NewCheck("Thin font", func(bool) { u.refreshPreview() })

	u.preview = canvas.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	u.preview.FillMode = canvas.ImageFillOriginal
	u.preview.ScaleMode = canvas.ImageScalePixels
	previewBox := container.NewHScroll(container.NewStack(canvas.NewRectangle(color.Black), u.preview))
	previewBox.SetMinSize(fyne.NewSize(560, 140))

	u.sendBtn = widget.NewButtonWithIcon("Send to cap", theme.MailSendIcon(), u.send)
	u.sendBtn.Importance = widget.HighImportance
	u.progress = widget.NewProgressBar()
	u.progress.Hide()
	u.msg = widget.NewLabel("")
	saveBtn := widget.NewButtonWithIcon("Save", theme.DocumentSaveIcon(), u.saveMessage)

	message := widget.NewCard("Message", "", container.NewVBox(
		u.text,
		container.NewHBox(widget.NewLabel("Colour"), u.colorSel, widget.NewLabel("Effect"), u.modeSel, u.thin),
		previewBox,
		container.NewHBox(u.sendBtn, saveBtn, u.msg),
		u.progress,
	))

	// --- saved messages
	u.saved = u.prefs.StringList("saved")
	u.savedList = widget.NewList(
		func() int { return len(u.saved) },
		func() fyne.CanvasObject {
			return container.NewBorder(nil, nil, nil, widget.NewButtonWithIcon("", theme.DeleteIcon(), nil), widget.NewLabel(""))
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			c := o.(*fyne.Container)
			col, txt := splitSaved(u.saved[i])
			c.Objects[0].(*widget.Label).SetText(fmt.Sprintf("%s  (%s)", txt, col))
			c.Objects[1].(*widget.Button).OnTapped = func() {
				u.saved = append(u.saved[:i:i], u.saved[i+1:]...)
				u.prefs.SetStringList("saved", u.saved)
				u.savedList.UnselectAll()
				u.savedList.Refresh()
			}
		})
	u.savedList.OnSelected = func(i widget.ListItemID) {
		col, txt := splitSaved(u.saved[i])
		u.colorSel.SetSelected(col)
		u.text.SetText(txt)
	}
	savedBox := container.NewGridWrap(fyne.NewSize(560, 150), u.savedList)
	saved := widget.NewCard("Saved messages", "Stored only on this Mac", savedBox)

	// --- display controls
	bright := widget.NewSlider(1, 255)
	bright.SetValue(u.prefs.FloatWithFallback("bright", 128))
	bright.OnChangeEnded = func(v float64) {
		u.prefs.SetFloat("bright", v)
		u.do(func(c *ble.Cap) error { return c.Brightness(byte(v)) })
	}
	speed := widget.NewSlider(0, 255)
	u.speed = speed
	speed.SetValue(u.prefs.FloatWithFallback("speed", 128))
	speed.OnChangeEnded = func(v float64) {
		u.prefs.SetFloat("speed", v)
		u.do(func(c *ble.Cap) error {
			if c.Dialect == ble.DialectILed {
				return nil // iLed caps get the speed baked into the animation on the next Send
			}
			return c.Write(protocol.Speed(byte(v)), false)
		})
	}
	onBtn := widget.NewButton("Screen on", func() { u.do(func(c *ble.Cap) error { return c.Power(true) }) })
	offBtn := widget.NewButton("Screen off", func() { u.do(func(c *ble.Cap) error { return c.Power(false) }) })
	display := widget.NewCard("Display", "", container.NewVBox(
		container.NewBorder(nil, nil, widget.NewLabel("Brightness"), nil, bright),
		container.NewBorder(nil, nil, widget.NewLabel("Speed      "), nil, speed),
		container.NewHBox(onBtn, offBtn),
	))

	// --- advanced
	u.heightEntry = widget.NewEntry()
	u.heightEntry.SetText(strconv.Itoa(u.prefs.IntWithFallback("height", 16)))
	u.widthEntry = widget.NewEntry()
	u.widthEntry.SetText(strconv.Itoa(u.prefs.IntWithFallback("width", 32)))
	u.heightEntry.OnChanged = func(string) { u.refreshPreview() }
	u.widthEntry.OnChanged = func(string) { u.refreshPreview() }
	u.protoSel = widget.NewSelect([]string{"Auto (from the cap's name)", "iLed (iLedHat, iLedClock…)", "CoolLEDX"}, func(string) {
		if c := u.currentCap(); c != nil {
			c.Dialect = u.dialect(c.Name)
			u.updateModes(c.Dialect)
			u.addLog("protocol: " + string(c.Dialect))
		}
	})
	u.protoSel.SetSelectedIndex(u.prefs.IntWithFallback("proto", 0))
	u.logView = widget.NewLabel("")
	u.logView.TextStyle = fyne.TextStyle{Monospace: true}
	u.logView.Wrapping = fyne.TextWrapBreak
	u.logScroll = container.NewVScroll(u.logView)
	u.logScroll.SetMinSize(fyne.NewSize(560, 160))
	copyLog := widget.NewButtonWithIcon("Copy log", theme.ContentCopyIcon(), func() {
		u.w.Clipboard().SetContent(strings.Join(u.logLines, "\n"))
	})
	adv := widget.NewAccordion(
		widget.NewAccordionItem("Panel size (read from the cap when it connects)",
			container.NewHBox(widget.NewLabel("Height"), sized(u.heightEntry), widget.NewLabel("Width"), sized(u.widthEntry),
				widget.NewLabel("height must be a multiple of 8"))),
		widget.NewAccordionItem("Protocol and Bluetooth log",
			container.NewVBox(container.NewHBox(widget.NewLabel("Protocol"), u.protoSel, copyLog), u.logScroll)))

	picCard := u.buildPictureCard()
	u.needsCap = []fyne.Disableable{u.sendBtn, u.picture.sendBtn, bright, speed, onBtn, offBtn}
	u.setConnected(false)

	u.w.SetContent(container.NewVScroll(container.NewVBox(conn, message, picCard, display, saved, adv, layout.NewSpacer())))
	u.refreshPreview()
}

func sized(e *widget.Entry) fyne.CanvasObject {
	return container.NewGridWrap(fyne.NewSize(70, e.MinSize().Height), e)
}

func splitSaved(s string) (col, txt string) {
	if c, t, ok := strings.Cut(s, "|"); ok {
		return c, t
	}
	return "white", s
}

func (u *ui) setConnected(on bool) {
	for _, d := range u.needsCap {
		if on {
			d.Enable()
		} else {
			d.Disable()
		}
	}
	if on {
		u.connectBtn.Disable()
		u.disconnBtn.Enable()
	} else {
		u.connectBtn.Enable()
		u.disconnBtn.Disable()
	}
}

func (u *ui) panel() (h, w int, err error) {
	h, err1 := strconv.Atoi(strings.TrimSpace(u.heightEntry.Text))
	w, err2 := strconv.Atoi(strings.TrimSpace(u.widthEntry.Text))
	if err1 != nil || err2 != nil || h < 8 || h%8 != 0 || h > 64 || w < 8 || w > 1024 {
		return 0, 0, fmt.Errorf("panel size: height must be 8, 16, 24… and width 8–1024")
	}
	return h, w, nil
}

// frame renders the message in full colour. sys is true when the Mac's text
// system drew it (emoji or characters the built-in font lacks).
func (u *ui) frame() (f protocol.Frame444, sys bool, err error) {
	h, w, err := u.panel()
	if err != nil {
		return f, false, err
	}
	t := u.text.Text
	if t == "" {
		t = " "
	}
	return render.Frame(t, render.Options{Height: h, MinWidth: w, Color: u.colorSel.Selected, Bold: !u.thin.Checked})
}

// refreshPreview draws the message as round LEDs.
func (u *ui) refreshPreview() {
	if u.preview == nil || u.colorSel == nil || u.thin == nil || u.heightEntry == nil || u.widthEntry == nil {
		return
	}
	f, sys, err := u.frame()
	if err != nil {
		u.msg.SetText(err.Error())
		return
	}
	u.msg.SetText("")
	if sys {
		u.msg.SetText("Emoji / special characters: drawn with macOS fonts")
	}
	u.preview.Image = ledImage(f.W, f.H, func(x, y int) (color.RGBA, bool) {
		c := f.Px[y*f.W+x]
		r, g, b := protocol.RGB444(c[0])*17, protocol.RGB444(c[1])*17, protocol.RGB444(c[2])*17
		return color.RGBA{r, g, b, 255}, r|g|b != 0
	})
	u.preview.SetMinSize(fyne.NewSize(float32(f.W*8), float32(f.H*8)))
	u.preview.Refresh()
	u.renderPicture()
}

func b2u(b bool) uint8 {
	if b {
		return 255
	}
	return 0
}

func (u *ui) connect() {
	u.connectBtn.Disable()
	u.status.SetText("Searching for the cap…")
	go func() {
		c, err := ble.Connect("", 10*time.Second)
		fyne.Do(func() {
			if err != nil {
				u.status.SetText("Couldn't connect: " + err.Error())
				u.connectBtn.Enable()
				return
			}
			c.Dialect = u.dialect(c.Name)
			c.Log = u.addLog
			u.mu.Lock()
			u.cap = c
			u.mu.Unlock()
			u.updateModes(c.Dialect)
			info := ""
			if c.HasInfo && c.Panel.Height >= 8 && c.Panel.Height%8 == 0 {
				u.heightEntry.SetText(strconv.Itoa(c.Panel.Height))
				u.widthEntry.SetText(strconv.Itoa(c.Panel.Width))
				u.prefs.SetInt("height", c.Panel.Height)
				u.prefs.SetInt("width", c.Panel.Width)
				info = fmt.Sprintf(" — %d×%d, colour mode %d", c.Panel.Width, c.Panel.Height, c.Panel.ColorMode)
			}
			u.status.SetText("Connected to " + c.Name + info + " — protocol: " + string(c.Dialect))
			u.addLog(fmt.Sprintf("connected to %s%s, protocol %s", c.Name, info, c.Dialect))
			u.setConnected(true)
		})
	}()
}

func (u *ui) disconnect() {
	u.mu.Lock()
	if u.cap != nil {
		u.cap.Close()
		u.cap = nil
	}
	u.mu.Unlock()
	u.status.SetText("Disconnected")
	u.setConnected(false)
}

func (u *ui) currentCap() *ble.Cap {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.cap
}

func (u *ui) lostConnection(err error) {
	fyne.Do(func() {
		u.msg.SetText("Error: " + err.Error())
		u.disconnect()
		u.status.SetText("Connection lost. Connect again.")
	})
}

// do runs a cap command in the background.
func (u *ui) do(fn func(*ble.Cap) error) {
	c := u.currentCap()
	if c == nil {
		return
	}
	go func() {
		if err := fn(c); err != nil {
			u.lostConnection(err)
		}
	}()
}

// dialect applies the Protocol setting.
func (u *ui) dialect(name string) ble.Dialect {
	i := u.protoSel.SelectedIndex()
	u.prefs.SetInt("proto", i)
	switch i {
	case 1:
		return ble.DialectILed
	case 2:
		return ble.DialectCoolLEDX
	}
	return ble.DialectFor(name)
}

// updateModes offers only the effects the dialect can do.
func (u *ui) updateModes(d ble.Dialect) {
	opts := modeNames
	if d == ble.DialectILed {
		opts = []string{"Scroll left", "Scroll right", "Static"}
	}
	cur := u.modeSel.Selected
	u.modeSel.SetOptions(opts)
	for _, o := range opts {
		if o == cur {
			u.modeSel.SetSelected(cur)
			return
		}
	}
	u.modeSel.SetSelected(opts[0])
}

// addLog appends to the Bluetooth log; safe from any goroutine.
func (u *ui) addLog(line string) {
	line = time.Now().Format("15:04:05.000 ") + line
	fyne.Do(func() {
		u.logLines = append(u.logLines, line)
		if len(u.logLines) > 300 {
			u.logLines = u.logLines[len(u.logLines)-300:]
		}
		u.logView.SetText(strings.Join(u.logLines, "\n"))
		u.logScroll.ScrollToBottom()
	})
}

func (u *ui) send() {
	c := u.currentCap()
	if c == nil || strings.TrimSpace(u.text.Text) == "" {
		return
	}
	f, _, err := u.frame()
	if err != nil {
		u.msg.SetText(err.Error())
		return
	}
	mode := modeValues[u.modeSel.Selected]
	n := len([]rune(u.text.Text))
	u.prefs.SetString("lastText", u.text.Text)
	u.prefs.SetString("color", u.colorSel.Selected)
	u.prefs.SetString("mode", u.modeSel.Selected)
	h, w, _ := u.panel()
	u.prefs.SetInt("height", h)
	u.prefs.SetInt("width", w)

	u.sendBtn.Disable()
	u.progress.SetValue(0)
	u.progress.Show()
	u.msg.SetText("Sending…")
	go func() {
		prog := func(i, total int) {
			fyne.Do(func() { u.progress.SetValue(float64(i) / float64(total)) })
		}
		var err error
		if c.Dialect == ble.DialectILed {
			// full colour: the text is one picture; the cap does the effect
			pic := f
			if mode == protocol.ModeStatic {
				pic = f.Crop((f.W-w)/2, w)
			}
			err = c.SendPicture([]protocol.Frame444{pic}, []int{0}, mode, byte(u.speed.Value), prog)
		} else {
			err = c.SendText(n, protocol.GridFrom444(f), mode, w, byte(u.speed.Value), prog)
		}
		if err != nil {
			u.addLog("send failed: " + err.Error())
			fyne.Do(func() {
				u.msg.SetText("Failed: " + err.Error() + " (see the log under Advanced)")
				u.progress.Hide()
				u.sendBtn.Enable()
			})
			return
		}
		fyne.Do(func() {
			u.msg.SetText("Sent ✓")
			u.progress.Hide()
			u.sendBtn.Enable()
		})
	}()
}

func (u *ui) saveMessage() {
	t := strings.TrimSpace(u.text.Text)
	if t == "" {
		return
	}
	entry := u.colorSel.Selected + "|" + t
	list := []string{entry}
	for _, s := range u.saved {
		if s != entry {
			list = append(list, s)
		}
	}
	if len(list) > 50 {
		list = list[:50]
	}
	u.saved = list
	u.prefs.SetStringList("saved", list)
	u.savedList.Refresh()
}
