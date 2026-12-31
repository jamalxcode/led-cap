// Command ledcap is a native macOS app that controls a CoolLED-family LED cap
// over Bluetooth. Text goes only from this Mac to the cap. The one network
// feature is Help > Check for Updates, which reads this app's public GitHub
// releases when the user clicks it (see package update).
package main

import (
	"fmt"
	"slices"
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
	"github.com/jamalxcode/led-cap/message"
	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
	"github.com/jamalxcode/led-cap/session"
	"github.com/jamalxcode/led-cap/stage"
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
	preview     *ledPlayer
	colorBase   string   // the message colour: a name or #RRGGBB
	words       []string // colour per word, "" = message colour
	wordSel     *widget.Select
	setting     bool // controls are being set by code
	sendBtn     *widget.Button
	progress    *widget.ProgressBar
	msg         *widget.Label
	saved       []message.Message
	savedList   *widget.List
	needsCap    []fyne.Disableable
	speed       *widget.Slider
	protoSel    *widget.Select
	logView     *widget.Label
	logScroll   *container.Scroll
	logLines    []string
	logShown    bool // drawing the log on every packet is slow, so only when it's open
	picture     picture
	party       partyCard
	draw        drawPage
	list        listPage
	clock       clockPage
	stage       *stage.Stage
	keep        bool // stay connected: reconnect if the link drops
	connGen     int  // changes on every connect or disconnect

	dot         *canvas.Circle
	note        *widget.Label
	bright      *widget.Slider
	onBtn       *widget.Button
	offBtn      *widget.Button
	savedEmpty  *widget.Label
	savedBox    fyne.CanvasObject
	pages       []nav
	areas       []*area
	content     *fyne.Container
	now         nowBar
	sidebarList *widget.List
	page        string // title of the page on screen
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
	ble.OnLost(u.onLost)
	u.w.Resize(fyne.NewSize(float32(u.prefs.FloatWithFallback("winW", 820)), float32(u.prefs.FloatWithFallback("winH", 640))))
	u.w.SetOnClosed(func() {
		sz := u.w.Canvas().Size()
		u.prefs.SetFloat("winW", float64(sz.Width))
		u.prefs.SetFloat("winH", float64(sz.Height))
		u.saveDraft()
		u.keep = false
		if c := u.currentCap(); c != nil {
			c.Close()
		}
	})
	u.w.SetMaster()
	a.Lifecycle().SetOnStarted(u.connect) // looks for the cap right away
	u.w.ShowAndRun()
}

func (u *ui) build() {
	u.stage = stage.New(func(st stage.State) {
		stayAwake(st.Playing || st.Armed)
		fyne.Do(func() { u.stageChanged(st) })
	})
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
	u.msg = widget.NewLabel("Switch the cap on and close the CoolLED1248 phone app. LED Cap looks for the cap by itself.")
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
	u.heightEntry.OnChanged = func(string) { u.panelChanged() }
	u.widthEntry.OnChanged = func(string) { u.panelChanged() }
	u.protoSel = widget.NewSelect([]string{"Automatic (from the cap's name)", "iLed (iLedHat, iLedClock…)", "CoolLEDX"}, func(string) {
		if c := u.currentCap(); c != nil {
			c.SetDialect(u.dialect(c.Name))
			u.addLog("protocol: " + string(c.Dialect()))
		}
		u.updateModes()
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
	drawP := u.buildDrawPage()
	playP := u.buildPlaylistPage()
	clockP := u.buildClockPage()

	u.pages = []nav{
		{countTitle, theme.HistoryIcon(), clockP},
		{showsTitle, theme.MediaPlayIcon(), partyPage},
		{playlistTitle, theme.MediaSkipNextIcon(), playP},
		{messageTitle, theme.DocumentCreateIcon(), message},
		{savedTitle, theme.ListIcon(), savedPage},
		{pictureTitle, theme.FileImageIcon(), picPage},
		{drawTitle, theme.ColorChromaticIcon(), drawP},
		{displayTitle, theme.ColorPaletteIcon(), display},
	}
	u.areas = []*area{
		{countTitle, theme.HistoryIcon(), []string{countTitle}, countTitle},
		{"Shows", theme.MediaPlayIcon(), []string{showsTitle, playlistTitle}, showsTitle},
		{"Create", theme.DocumentCreateIcon(), []string{messageTitle, savedTitle, pictureTitle, drawTitle}, messageTitle},
		{displayTitle, theme.ColorPaletteIcon(), []string{displayTitle}, displayTitle},
	}
	content := container.NewStack()
	u.content = content
	side, list := u.sidebar()
	u.sidebarList = list
	split := container.New(sidebarLayout{width: 200}, side, widget.NewSeparator(), content)

	u.needsCap = []fyne.Disableable{u.sendBtn, u.picture.sendBtn, u.draw.sendBtn, u.bright, u.speed, u.onBtn, u.offBtn}
	u.setConnected(false)

	u.w.SetContent(container.NewBorder(
		container.NewVBox(toolbar, widget.NewSeparator()),
		container.NewVBox(u.buildNowBar(), widget.NewSeparator(), statusBar),
		nil, nil, split))
	list.Select(0)
	u.updateModes()
	u.refreshPreview()
}

func (u *ui) buildMessagePage() fyne.CanvasObject {
	u.text = widget.NewEntry()
	u.text.SetPlaceHolder("Type your message")
	u.text.SetText(u.prefs.StringWithFallback("lastText", "HAPPY NEW YEAR 2027"))
	u.text.OnChanged = func(string) { u.fillWords(); u.refreshPreview() }
	u.text.OnSubmitted = func(string) { u.send() }

	u.words = strings.Split(u.prefs.String("words"), ",")
	u.colorSel = widget.NewSelect(append(append([]string{}, colorNames...), customColor), u.colorPicked)
	u.setting = true
	u.wordSel = widget.NewSelect([]string{allWords}, func(string) { u.showWordColor() })
	u.colorBase = u.prefs.StringWithFallback("color", "white")
	u.setting = false
	u.modeSel = widget.NewSelect(modeNames, nil)
	u.modeSel.SetSelected(u.prefs.StringWithFallback("mode", "Scroll left"))
	u.modeSel.OnChanged = func(string) { u.refreshPreview() }
	u.thin = widget.NewCheck("Thin letters", func(bool) { u.refreshPreview() })
	u.preview = newLEDPlayer()
	u.note = caption("")
	u.fillWords()
	u.wordSel.SetSelectedIndex(0)

	u.sendBtn = widget.NewButtonWithIcon("Send to Cap", theme.MailSendIcon(), u.send)
	u.sendBtn.Importance = widget.HighImportance
	saveBtn := widget.NewButton("Save Message", u.saveMessage)

	return pageView("Message", "Type text or emoji. Press Return or ⌘Return to send it.",
		container.NewVBox(
			group(u.text),
			section("Style"),
			group(form(
				widget.NewLabel("Colour:"), container.NewHBox(u.colorSel, widget.NewLabel("for"), wide(170, u.wordSel)),
				widget.NewLabel("Effect:"), container.NewHBox(u.modeSel),
				widget.NewLabel("Font:"), u.thin,
			)),
			section("Preview"),
			ledBox(u.preview.img),
			u.note,
		),
		saveBtn, u.sendBtn)
}

func (u *ui) buildSavedPage() fyne.CanvasObject {
	for _, s := range u.prefs.StringList("saved") {
		u.saved = append(u.saved, message.Parse(s))
	}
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
			c.Objects[0].(*widget.Label).SetText(describe(u.saved[i]))
			c.Objects[1].(*widget.Button).OnTapped = func() {
				u.saved = append(u.saved[:i:i], u.saved[i+1:]...)
				u.storeSaved()
				u.savedList.UnselectAll()
				u.savedList.Refresh()
				u.syncSavedEmpty()
			}
		})
	u.savedList.OnSelected = func(i widget.ListItemID) {
		u.useMessage(u.saved[i])
		u.savedList.UnselectAll()
		u.showPage(messageTitle)
	}
	u.savedEmpty = empty
	u.savedBox = group(container.NewGridWrap(fyne.NewSize(480, 320), u.savedList))
	u.syncSavedEmpty()
	return pageView("Saved Messages", "Stored only on this Mac. Click one to use it, with its colours and effect.",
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
			widget.NewLabel("Scroll speed:"), container.NewBorder(nil, nil, tag("Slow"), tag("Fast"), u.speed),
			widget.NewLabel("Screen:"), container.NewHBox(u.onBtn, u.offBtn),
		)))
}

func (u *ui) screen(on bool) { u.do(func(c *ble.Cap) error { return c.Power(on) }) }

// The pages that code refers to by name.
const (
	countTitle    = "Count 27"
	showsTitle    = "New Year Shows"
	playlistTitle = "Playlist"
	messageTitle  = "Message"
	pictureTitle  = "Picture"
	drawTitle     = "Draw"
	savedTitle    = "Saved Messages"
	displayTitle  = "Display"
)

// showPage opens a page and marks its place in the sidebar.
func (u *ui) showPage(title string) {
	for i, a := range u.areas {
		if slices.Contains(a.pages, title) {
			u.turnTo(a, title)
			u.sidebarList.Select(i)
		}
	}
}

func sized(e *widget.Entry) fyne.CanvasObject {
	return container.NewGridWrap(fyne.NewSize(70, e.MinSize().Height), e)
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
	return render.Frame(t, render.Options{Height: h, MinWidth: w, Color: u.colorBase, Words: u.words, Bold: !u.thin.Checked})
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
	_, w, _ := u.panel()
	u.preview.play(messageShow(f, u.modeKey(), w).Preview(w))
}

func (u *ui) setDot(n fyne.ThemeColorName) {
	u.dot.FillColor = theme.Color(n)
	u.dot.Refresh()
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

// updateModes offers only the effects that work on the cap: the connected one,
// or the kind seen last.
func (u *ui) updateModes() {
	if u.modeSel == nil || u.picture.modeSel == nil {
		return
	}
	d := ble.Dialect(u.prefs.StringWithFallback("dialect", string(ble.DialectILed)))
	if u.protoSel.SelectedIndex() > 0 {
		d = u.dialect("")
	}
	if c := u.currentCap(); c != nil {
		d = c.Dialect()
		u.prefs.SetString("dialect", string(d))
	}
	allowed := session.Effects(d)
	var opts []string
	for _, n := range modeNames {
		if slices.Contains(allowed, modeValues[n]) {
			opts = append(opts, n)
		}
	}
	for _, sel := range []*widget.Select{u.modeSel, u.picture.modeSel} {
		sel.SetOptions(opts)
		if !slices.Contains(opts, sel.Selected) {
			sel.SetSelected(opts[0])
		}
	}
}

// addLog appends to the Bluetooth log; safe from any goroutine.
func (u *ui) addLog(line string) {
	line = time.Now().Format("15:04:05.000 ") + line
	fyne.Do(func() {
		u.logLines = append(u.logLines, line)
		if len(u.logLines) > 300 {
			u.logLines = u.logLines[len(u.logLines)-300:]
		}
		if u.logShown {
			u.showLogLines()
		}
	})
}

func (u *ui) showLogLines() {
	u.logView.SetText(strings.Join(u.logLines, "\n"))
	u.logScroll.ScrollToBottom()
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
	u.stage.Stop()
	mode := modeValues[u.modeSel.Selected]
	n := len([]rune(u.text.Text))
	u.prefs.SetString("lastText", u.text.Text)
	u.prefs.SetString("color", u.colorBase)
	u.prefs.SetString("words", strings.Join(u.words, ","))
	u.prefs.SetString("mode", u.modeSel.Selected)
	h, w, _ := u.panel()
	u.prefs.SetInt("height", h)
	u.prefs.SetInt("width", w)
	speed := byte(u.speed.Value)
	u.upload("Message", "Message: "+strings.TrimSpace(u.text.Text), u.sendBtn, func(prog func(i, n int)) error {
		return c.SendFrame(f, n, mode, w, speed, prog)
	})
}

// upload runs one send in the background with the progress bar and a result line.
// now is how the bar at the bottom names it, or "" if it leaves the cap dark.
func (u *ui) upload(what, now string, btn *widget.Button, send func(prog func(i, n int)) error) {
	btn.Disable()
	u.progress.SetValue(0)
	u.progress.Show()
	u.msg.SetText("Sending " + strings.ToLower(what) + "…")
	go func() {
		err := send(func(i, n int) { fyne.Do(func() { u.progress.SetValue(float64(i) / float64(n)) }) })
		fyne.Do(func() {
			u.progress.Hide()
			if u.currentCap() != nil {
				btn.Enable()
			}
			if err != nil {
				u.addLog(what + " failed: " + err.Error())
				u.msg.SetText(what + " failed: " + err.Error() + " (see View → Bluetooth Log)")
				u.checkAlive()
				return
			}
			u.msg.SetText(what + " sent ✓")
			u.setNow(now, "")
		})
	}()
}

// currentMessage is what the Message page says now.
func (u *ui) currentMessage() message.Message {
	m := message.Message{Text: strings.TrimSpace(u.text.Text), Color: u.colorBase, Effect: u.modeKey(), Thin: u.thin.Checked}
	if strings.Join(u.words, "") != "" {
		m.Words = slices.Clone(u.words)
	}
	return m
}

func (u *ui) saveMessage() {
	m := u.currentMessage()
	if m.Text == "" {
		return
	}
	list := []message.Message{m}
	for _, s := range u.saved {
		if s.String() != m.String() {
			list = append(list, s)
		}
	}
	u.saved = list[:min(len(list), 50)]
	u.storeSaved()
	u.savedList.Refresh()
	u.syncSavedEmpty()
	u.msg.SetText("Saved “" + m.Text + "”")
}
