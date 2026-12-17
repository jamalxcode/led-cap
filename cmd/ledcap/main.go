// Command ledcap is a native macOS app that controls a CoolLED-family LED cap
// over Bluetooth. Text goes only from this Mac to the cap. The one network
// feature is Help > Check for Updates, which reads this app's public GitHub
// releases when the user clicks it (see package update).
package main

import (
	"fmt"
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
	party       partyCard

	dot         *canvas.Circle
	note        *widget.Label
	bright      *widget.Slider
	onBtn       *widget.Button
	offBtn      *widget.Button
	savedEmpty  *widget.Label
	savedBox    fyne.CanvasObject
	pages       []nav
	sidebarList *widget.List
	menu        *fyne.MainMenu
	capItems    map[string]*fyne.MenuItem
	settingsWin fyne.Window
	logWin      fyne.Window
}

func main() {
	a := app.NewWithID("com.jamalxcode.ledcap")
	a.Settings().SetTheme(newMacTheme())
	u := &ui{a: a, w: a.NewWindow("LED Cap"), prefs: a.Preferences()}
	u.build()
	u.buildMenu()
	u.w.Resize(fyne.NewSize(float32(u.prefs.FloatWithFallback("winW", 820)), float32(u.prefs.FloatWithFallback("winH", 640))))
	u.w.SetOnClosed(func() {
		sz := u.w.Canvas().Size()
		u.prefs.SetFloat("winW", float64(sz.Width))
		u.prefs.SetFloat("winH", float64(sz.Height))
		u.mu.Lock()
		if u.cap != nil {
			u.cap.Close()
		}
		u.mu.Unlock()
	})
	u.w.SetMaster()
	u.w.ShowAndRun()
}

func (u *ui) build() {
	// --- toolbar: connection state on the left, Connect on the right
	u.status = widget.NewLabel("Not connected")
	u.status.Truncation = fyne.TextTruncateEllipsis
	u.dot = canvas.NewCircle(theme.Color(theme.ColorNameDisabled))
	dot := container.NewCenter(container.NewGridWrap(fyne.NewSize(10, 10), u.dot))
	u.connectBtn = widget.NewButtonWithIcon("Connect", theme.SearchIcon(), u.toggleConnection)
	u.connectBtn.Importance = widget.HighImportance
	toolbar := container.New(layout.NewCustomPaddedLayout(6, 6, 14, 10),
		container.NewBorder(nil, nil, container.NewHBox(dot), u.connectBtn, u.status))

	// --- status bar: progress and the last result
	u.progress = widget.NewProgressBar()
	u.progress.Hide()
	u.msg = widget.NewLabel("Close the CoolLED1248 phone app, switch the cap on, then Connect.")
	u.msg.Truncation = fyne.TextTruncateEllipsis
	u.msg.SizeName = theme.SizeNameCaptionText
	statusBar := container.New(layout.NewCustomPaddedLayout(0, 0, 12, 12),
		container.NewBorder(nil, nil, nil, container.NewGridWrap(fyne.NewSize(160, 18), u.progress), u.msg))

	// --- settings (panel size, protocol) live in the Settings window, but
	// the widgets exist from the start because sending reads them.
	u.heightEntry = widget.NewEntry()
	u.heightEntry.SetText(strconv.Itoa(u.prefs.IntWithFallback("height", 16)))
	u.widthEntry = widget.NewEntry()
	u.widthEntry.SetText(strconv.Itoa(u.prefs.IntWithFallback("width", 32)))
	u.heightEntry.OnChanged = func(string) { u.refreshPreview() }
	u.widthEntry.OnChanged = func(string) { u.refreshPreview() }
	u.protoSel = widget.NewSelect([]string{"Automatic (from the cap's name)", "iLed (iLedHat, iLedClock…)", "CoolLEDX"}, func(string) {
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

	// --- pages
	message := u.buildMessagePage()
	partyPage := u.buildPartyCard()
	picPage := u.buildPictureCard()
	savedPage := u.buildSavedPage()
	display := u.buildDisplayPage()

	u.pages = []nav{
		{"Message", theme.DocumentCreateIcon(), message},
		{"Birthday Party", theme.MediaPlayIcon(), partyPage},
		{"Picture", theme.FileImageIcon(), picPage},
		{"Saved Messages", theme.ListIcon(), savedPage},
		{"Display", theme.ColorPaletteIcon(), display},
	}
	content := container.NewStack()
	side, list := u.sidebar(u.pages, content)
	u.sidebarList = list
	split := container.New(sidebarLayout{width: 200}, side, widget.NewSeparator(), content)

	u.needsCap = []fyne.Disableable{u.sendBtn, u.picture.sendBtn, u.bright, u.speed, u.onBtn, u.offBtn}
	u.setConnected(false)

	u.w.SetContent(container.NewBorder(
		container.NewVBox(toolbar, widget.NewSeparator()),
		container.NewVBox(widget.NewSeparator(), statusBar),
		nil, nil, split))
	list.Select(u.prefs.IntWithFallback("page", 0))
	u.refreshPreview()
}

func (u *ui) buildMessagePage() fyne.CanvasObject {
	u.text = widget.NewEntry()
	u.text.SetPlaceHolder("Type your message")
	u.text.SetText(u.prefs.StringWithFallback("lastText", "HELLO"))
	u.text.OnChanged = func(string) { u.refreshPreview() }
	u.text.OnSubmitted = func(string) { u.send() }

	u.colorSel = widget.NewSelect(colorNames, func(string) { u.refreshPreview() })
	u.colorSel.SetSelected(u.prefs.StringWithFallback("color", "white"))
	u.modeSel = widget.NewSelect(modeNames, nil)
	u.modeSel.SetSelected(u.prefs.StringWithFallback("mode", "Scroll left"))
	u.thin = widget.NewCheck("Thin letters", func(bool) { u.refreshPreview() })
	u.preview = newLEDImage()
	u.note = caption("")

	u.sendBtn = widget.NewButtonWithIcon("Send to Cap", theme.MailSendIcon(), u.send)
	u.sendBtn.Importance = widget.HighImportance
	saveBtn := widget.NewButton("Save Message", u.saveMessage)

	return pageView("Message", "Type text or emoji. Press Return or ⌘Return to send it.",
		container.NewVBox(
			group(u.text),
			section("Style"),
			group(form(
				widget.NewLabel("Colour:"), container.NewHBox(u.colorSel),
				widget.NewLabel("Effect:"), container.NewHBox(u.modeSel),
				widget.NewLabel("Font:"), u.thin,
			)),
			section("Preview"),
			ledBox(u.preview),
			u.note,
		),
		saveBtn, u.sendBtn)
}

func (u *ui) buildSavedPage() fyne.CanvasObject {
	u.saved = u.prefs.StringList("saved")
	empty := caption("No saved messages yet. On the Message page, choose Save Message (⌘S).")
	u.savedList = widget.NewList(
		func() int { return len(u.saved) },
		func() fyne.CanvasObject {
			del := widget.NewButtonWithIcon("", theme.DeleteIcon(), nil)
			del.Importance = widget.LowImportance
			return container.NewBorder(nil, nil, nil, del, widget.NewLabel(""))
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			c := o.(*fyne.Container)
			col, txt := splitSaved(u.saved[i])
			c.Objects[0].(*widget.Label).SetText(fmt.Sprintf("%s  ·  %s", txt, col))
			c.Objects[1].(*widget.Button).OnTapped = func() {
				u.saved = append(u.saved[:i:i], u.saved[i+1:]...)
				u.prefs.SetStringList("saved", u.saved)
				u.savedList.UnselectAll()
				u.savedList.Refresh()
				u.syncSavedEmpty()
			}
		})
	u.savedList.OnSelected = func(i widget.ListItemID) {
		col, txt := splitSaved(u.saved[i])
		u.colorSel.SetSelected(col)
		u.text.SetText(txt)
		u.savedList.UnselectAll()
		u.showPage(0)
	}
	u.savedEmpty = empty
	u.savedBox = group(container.NewGridWrap(fyne.NewSize(480, 320), u.savedList))
	u.syncSavedEmpty()
	return pageView("Saved Messages", "Stored only on this Mac. Click one to put it in the Message page.",
		container.NewVBox(empty, u.savedBox))
}

func (u *ui) syncSavedEmpty() {
	if len(u.saved) == 0 {
		u.savedEmpty.Show()
		u.savedBox.Hide()
	} else {
		u.savedEmpty.Hide()
		u.savedBox.Show()
	}
}

func (u *ui) buildDisplayPage() fyne.CanvasObject {
	u.bright = widget.NewSlider(1, 255)
	u.bright.SetValue(u.prefs.FloatWithFallback("bright", 128))
	u.bright.OnChangeEnded = func(v float64) {
		u.prefs.SetFloat("bright", v)
		u.do(func(c *ble.Cap) error { return c.Brightness(byte(v)) })
	}
	u.speed = widget.NewSlider(0, 255)
	u.speed.SetValue(u.prefs.FloatWithFallback("speed", 128))
	u.speed.OnChangeEnded = func(v float64) {
		u.prefs.SetFloat("speed", v)
		u.do(func(c *ble.Cap) error { return c.Speed(byte(v)) }) // iLed caps take it with the next Send
	}
	u.onBtn = widget.NewButton("Turn On", func() { u.screen(true) })
	u.offBtn = widget.NewButton("Turn Off", func() { u.screen(false) })
	return pageView("Display", "These apply to the connected cap.",
		group(form(
			widget.NewLabel("Brightness:"), container.NewBorder(nil, nil, widget.NewIcon(theme.VisibilityOffIcon()), widget.NewIcon(theme.VisibilityIcon()), u.bright),
			widget.NewLabel("Scroll speed:"), container.NewBorder(nil, nil, caption("Slow"), caption("Fast"), u.speed),
			widget.NewLabel("Screen:"), container.NewHBox(u.onBtn, u.offBtn),
		)))
}

func (u *ui) screen(on bool) { u.do(func(c *ble.Cap) error { return c.Power(on) }) }

// showPage selects a sidebar entry.
func (u *ui) showPage(i int) {
	if u.sidebarList != nil {
		u.sidebarList.Select(i)
	}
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
	u.connectBtn.Enable()
	if on {
		u.connectBtn.SetText("Disconnect")
		u.connectBtn.SetIcon(theme.CancelIcon())
		u.connectBtn.Importance = widget.MediumImportance
		u.setDot(theme.ColorNameSuccess)
	} else {
		u.connectBtn.SetText("Connect")
		u.connectBtn.SetIcon(theme.SearchIcon())
		u.connectBtn.Importance = widget.HighImportance
		u.setDot(theme.ColorNameDisabled)
	}
	u.connectBtn.Refresh()
	u.setMenuConnected(on)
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
		u.note.SetText(err.Error())
		return
	}
	u.note.SetText("")
	if sys {
		u.note.SetText("Emoji and special characters are drawn with macOS fonts.")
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

func (u *ui) setDot(n fyne.ThemeColorName) {
	u.dot.FillColor = theme.Color(n)
	u.dot.Refresh()
}

func (u *ui) toggleConnection() {
	if u.currentCap() != nil {
		u.disconnect()
	} else {
		u.connect()
	}
}

func (u *ui) connect() {
	if u.currentCap() != nil {
		return
	}
	u.connectBtn.Disable()
	u.setDot(theme.ColorNameWarning)
	u.status.SetText("Searching for the cap…")
	go func() {
		c, err := ble.Connect("", 10*time.Second)
		fyne.Do(func() {
			if err != nil {
				u.status.SetText("Couldn't connect: " + err.Error())
				u.setConnected(false)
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
				info = fmt.Sprintf(" · %d×%d", c.Panel.Width, c.Panel.Height)
			}
			u.status.SetText("Connected to " + c.Name + info)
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
		err := c.SendFrame(f, n, mode, w, byte(u.speed.Value), prog)
		if err != nil {
			u.addLog("send failed: " + err.Error())
			fyne.Do(func() {
				u.msg.SetText("Failed: " + err.Error() + " (see View → Bluetooth Log)")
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
	u.syncSavedEmpty()
	u.msg.SetText("Saved “" + t + "”")
}
