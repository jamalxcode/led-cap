package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jamalxcode/led-cap/art"
	"github.com/jamalxcode/led-cap/protocol"
	"github.com/jamalxcode/led-cap/render"
)

var drawColors = []string{"#FFFFFF", "#FF0000", "#FF8800", "#FFDD00", "#00CC00", "#00FFFF", "#0044FF", "#9900FF", "#FF44AA", "#884400"}

const (
	toolPen = iota
	toolErase
	toolFill
)

type drawPage struct {
	ed       *art.Editor
	saved    []art.Drawing
	name     string // the open drawing's name, "" if new
	board    *board
	tool     int
	color    protocol.RGB
	swatch   *canvas.Rectangle
	frameLbl *widget.Label
	openSel  *widget.Select
	delay    *widget.Slider
	sendBtn  *widget.Button
	playing  bool
	playBtn  *widget.Button
	player   *ledPlayer
}

// buildDrawPage is the pixel editor.
func (u *ui) buildDrawPage() fyne.CanvasObject {
	d := &u.draw
	d.saved = art.ParseList(u.prefs.String("drawings"))
	h, w, err := u.panel()
	if err != nil {
		h, w = 16, 32
	}
	draft := art.ParseList(u.prefs.String("drawingDraft"))
	if len(draft) == 1 {
		d.ed = art.NewEditor(draft[0], w, h)
		d.name = draft[0].Name
	} else {
		d.ed = art.NewEditor(*art.New(w, h), w, h)
	}
	d.color = protocol.RGB{255, 0, 0}
	d.board = newBoard(d)
	d.swatch = canvas.NewRectangle(color.NRGBA{255, 0, 0, 255})
	d.swatch.CornerRadius = 5
	d.swatch.StrokeColor, d.swatch.StrokeWidth = color.Gray{128}, 1
	d.frameLbl = widget.NewLabel("")

	var tools *widget.RadioGroup
	tools = widget.NewRadioGroup([]string{"Pen", "Eraser", "Fill"}, func(s string) {
		d.tool = max(slices.Index(tools.Options, s), 0)
	})
	tools.Horizontal, tools.Required = true, true
	tools.SetSelected("Pen")

	pick := func(c protocol.RGB) {
		d.color = c
		d.swatch.FillColor = color.NRGBA{c[0], c[1], c[2], 255}
		d.swatch.Refresh()
		if d.tool == toolErase {
			tools.SetSelected("Pen")
		}
	}
	colors := container.NewHBox(container.NewGridWrap(fyne.NewSize(34, 26), d.swatch), widget.NewSeparator())
	for _, hex := range drawColors {
		c, _, _ := render.ParseColor(hex)
		colors.Add(newSwatch(color.NRGBA{c[0], c[1], c[2], 255}, func() { pick(c) }))
	}
	colors.Add(widget.NewButton("Other…", func() {
		u.pickColor(func(hex string) { c, _, _ := render.ParseColor(hex); pick(c) })
	}))

	edit := func(f func()) func() { return func() { u.stopDrawing(); f(); u.redraw() } }
	icon := func(r fyne.Resource, f func()) *widget.Button { return widget.NewButtonWithIcon("", r, edit(f)) }
	actions := container.NewHBox(
		widget.NewButtonWithIcon("Undo", theme.ContentUndoIcon(), edit(func() { d.ed.Undo() })),
		widget.NewButtonWithIcon("Clear", theme.ContentClearIcon(), edit(func() { d.ed.Clear() })),
		widget.NewLabel("Move:"),
		icon(theme.NavigateBackIcon(), func() { d.ed.Shift(-1, 0) }),
		icon(theme.NavigateNextIcon(), func() { d.ed.Shift(1, 0) }),
		icon(theme.MoveUpIcon(), func() { d.ed.Shift(0, -1) }),
		icon(theme.MoveDownIcon(), func() { d.ed.Shift(0, 1) }),
	)
	d.playBtn = widget.NewButtonWithIcon("Play", theme.MediaPlayIcon(), func() {
		if d.playing {
			u.stopDrawing()
			u.redraw()
			return
		}
		h, w, err := u.panel()
		if err != nil {
			return
		}
		d.playing = true
		d.playBtn.SetText("Stop")
		s := d.ed.Drawing().Show(w, h)
		d.player.play(s.Frames, s.Delays)
	})
	frames := container.NewHBox(
		icon(theme.NavigateBackIcon(), func() { d.ed.Select(d.ed.Cur - 1) }),
		d.frameLbl,
		icon(theme.NavigateNextIcon(), func() { d.ed.Select(d.ed.Cur + 1) }),
		widget.NewButtonWithIcon("Add", theme.ContentAddIcon(), edit(func() {
			if err := d.ed.AddFrame(); err != nil {
				u.msg.SetText(err.Error())
			}
		})),
		widget.NewButtonWithIcon("Delete", theme.DeleteIcon(), edit(func() { d.ed.DeleteFrame() })),
		d.playBtn,
	)
	d.delay = widget.NewSlider(50, 1000)
	d.delay.Step = 50
	d.delay.SetValue(float64(d.ed.D.Delay))
	d.delay.OnChanged = func(v float64) { d.ed.D.Delay = int(v) }

	d.openSel = widget.NewSelect(nil, func(s string) {
		if i := slices.IndexFunc(d.saved, func(x art.Drawing) bool { return x.Name == s }); i >= 0 && !u.setting {
			u.openDrawing(d.saved[i])
		}
	})
	d.openSel.PlaceHolder = "(new drawing)"
	del := widget.NewButtonWithIcon("", theme.DeleteIcon(), u.deleteDrawing)
	fresh := widget.NewButton("New", func() {
		h, w, err := u.panel()
		if err != nil {
			return
		}
		// Undo isn't kept across drawings, so ask before dropping unsaved work.
		start := func() { u.openDrawing(*art.New(w, h)) }
		if u.drawingSaved() {
			start()
			return
		}
		dialog.ShowConfirm("New Drawing", "The drawing you're working on isn't saved. Start a new one anyway?", func(ok bool) {
			if ok {
				start()
			}
		}, u.w)
	})

	save := widget.NewButton("Save…", u.saveDrawing)
	d.sendBtn = widget.NewButtonWithIcon("Send to Cap", theme.MailSendIcon(), u.sendDrawing)
	d.sendBtn.Importance = widget.HighImportance
	u.listDrawings()
	u.redraw()

	bg := canvas.NewRectangle(color.Black)
	bg.CornerRadius = 8
	return pageView("Draw", "Click or drag on the LEDs. Add frames to make an animation.",
		container.NewVBox(
			container.NewStack(bg, container.NewPadded(container.NewHScroll(container.NewCenter(d.board)))),
			group(form(
				widget.NewLabel("Tool:"), container.NewHBox(tools),
				widget.NewLabel("Colour:"), colors,
				widget.NewLabel("Edit:"), actions,
				widget.NewLabel("Frame:"), frames,
				widget.NewLabel("Speed:"), container.NewBorder(nil, nil, tag("Fast"), tag("Slow"), d.delay),
				widget.NewLabel("Drawing:"), container.NewHBox(container.NewGridWrap(fyne.NewSize(220, d.openSel.MinSize().Height), d.openSel), fresh, del),
			)),
		),
		save, d.sendBtn)
}

func (u *ui) redraw() {
	d := &u.draw
	d.board.show(d.ed.Frame())
	d.frameLbl.SetText(fmt.Sprintf("%d of %d", d.ed.Cur+1, len(d.ed.D.Frames)))
}

func (u *ui) stopDrawing() {
	d := &u.draw
	if d.playing {
		d.playing = false
		d.playBtn.SetText("Play")
		d.player.play(nil, nil)
	}
}

func (u *ui) drawingSaved() bool {
	d := &u.draw
	now := art.FormatList([]art.Drawing{d.ed.Drawing()})
	h, w := d.ed.Frame().H, d.ed.Frame().W
	blank := art.New(w, h)
	blank.Delay, blank.Name = d.ed.D.Delay, d.ed.D.Name
	if now == art.FormatList([]art.Drawing{*blank}) {
		return true
	}
	for _, s := range d.saved {
		if art.FormatList([]art.Drawing{s}) == now {
			return true
		}
	}
	return false
}

func (u *ui) openDrawing(x art.Drawing) {
	d := &u.draw
	h, w, err := u.panel()
	if err != nil {
		return
	}
	u.stopDrawing()
	d.ed, d.name = art.NewEditor(x, w, h), x.Name
	d.delay.SetValue(float64(x.Delay))
	u.listDrawings()
	u.redraw()
}

func (u *ui) listDrawings() {
	d := &u.draw
	names := make([]string, len(d.saved))
	for i, x := range d.saved {
		names[i] = x.Name
	}
	u.setting = true
	d.openSel.SetOptions(names)
	if slices.Contains(names, d.name) {
		d.openSel.SetSelected(d.name)
	} else {
		d.openSel.ClearSelected()
	}
	u.setting = false
}

func (u *ui) storeDrawings() { u.prefs.SetString("drawings", art.FormatList(u.draw.saved)) }

// saveDraft keeps the unfinished drawing for next time.
func (u *ui) saveDraft() {
	u.prefs.SetString("drawingDraft", art.FormatList([]art.Drawing{u.draw.ed.Drawing()}))
}

func (u *ui) saveDrawing() {
	d := &u.draw
	name := widget.NewEntry()
	name.SetText(d.name)
	if d.name == "" {
		name.SetText(fmt.Sprintf("Drawing %d", len(d.saved)+1))
	}
	f := dialog.NewForm("Save Drawing", "Save", "Cancel", []*widget.FormItem{widget.NewFormItem("Name", name)}, func(ok bool) {
		n := strings.TrimSpace(name.Text)
		if !ok || n == "" {
			return
		}
		store := func() {
			d.ed.D.Name, d.name = n, n
			x := d.ed.Drawing()
			if i := slices.IndexFunc(d.saved, func(s art.Drawing) bool { return s.Name == n }); i >= 0 {
				d.saved[i] = x
			} else {
				d.saved = append([]art.Drawing{x}, d.saved...)
			}
			u.storeDrawings()
			u.listDrawings()
			u.msg.SetText("Saved “" + n + "”")
		}
		if n != d.name && slices.ContainsFunc(d.saved, func(s art.Drawing) bool { return s.Name == n }) {
			dialog.ShowConfirm("Replace Drawing", "There's already a drawing called “"+n+"”. Replace it?", func(ok bool) {
				if ok {
					store()
				}
			}, u.w)
			return
		}
		store()
	}, u.w)
	f.Resize(fyne.NewSize(360, 160))
	f.Show()
}

func (u *ui) deleteDrawing() {
	d := &u.draw
	i := slices.IndexFunc(d.saved, func(s art.Drawing) bool { return s.Name == d.name })
	if i < 0 {
		return
	}
	dialog.ShowConfirm("Delete Drawing", "Delete “"+d.name+"”? It stays on this page until you start a new one.", func(ok bool) {
		if !ok {
			return
		}
		d.saved = slices.Delete(d.saved, i, i+1)
		d.name, d.ed.D.Name = "", ""
		u.storeDrawings()
		u.listDrawings()
	}, u.w)
}

func (u *ui) sendDrawing() {
	c := u.currentCap()
	h, w, err := u.panel()
	if c == nil || err != nil {
		return
	}
	u.stage.Stop()
	u.saveDraft()
	s := u.draw.ed.Drawing().Show(w, h)
	u.upload("Drawing", "Drawing", u.draw.sendBtn, func(prog func(i, n int)) error { return s.Send(c.Session, w, 128, prog) })
}

// panelChanged refits everything drawn for the panel's size.
func (u *ui) panelChanged() {
	u.refreshPreview()
	u.renderPicture()
	if u.clock.players != nil {
		u.previewClock()
	}
	h, w, err := u.panel()
	if d := &u.draw; err == nil && d.ed != nil && (d.ed.Frame().W != w || d.ed.Frame().H != h) {
		u.stopDrawing()
		d.ed = art.NewEditor(d.ed.Drawing(), w, h)
		u.redraw()
	}
}

const ledPx = 16 // size of one LED on the drawing board

// board is the LED grid you draw on.
type board struct {
	widget.BaseWidget
	d      *drawPage
	lx, ly int
	down   bool
}

var (
	_ desktop.Mouseable  = (*board)(nil)
	_ fyne.Draggable     = (*board)(nil)
	_ desktop.Cursorable = (*board)(nil)
)

func newBoard(d *drawPage) *board {
	b := &board{d: d}
	d.player = newLEDPlayer()
	d.player.img.FillMode = canvas.ImageFillStretch
	d.player.scale = ledPx
	b.ExtendBaseWidget(b)
	return b
}

func (b *board) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(b.d.player.img) }
func (b *board) Cursor() desktop.Cursor              { return desktop.CrosshairCursor }
func (b *board) show(f protocol.Frame444)            { b.d.player.set(f); b.Refresh() }

func (b *board) at(p fyne.Position) (int, int) { return int(p.X) / ledPx, int(p.Y) / ledPx }

func (b *board) MouseDown(e *desktop.MouseEvent) {
	if b.d.playing {
		return
	}
	b.down = true
	b.lx, b.ly = b.at(e.Position)
	b.d.ed.Begin()
	if b.d.tool == toolFill {
		b.d.ed.Fill(b.lx, b.ly, b.d.color)
	} else {
		b.d.ed.Line(b.lx, b.ly, b.lx, b.ly, b.ink())
	}
	b.show(b.d.ed.Frame())
}

func (b *board) ink() protocol.RGB {
	if b.d.tool == toolErase {
		return protocol.RGB{}
	}
	return b.d.color
}

func (b *board) MouseUp(*desktop.MouseEvent) { b.down = false }
func (b *board) DragEnd()                    { b.down = false }

func (b *board) Dragged(e *fyne.DragEvent) {
	if !b.down || b.d.tool == toolFill {
		return
	}
	x, y := b.at(e.Position)
	b.d.ed.Line(b.lx, b.ly, x, y, b.ink())
	b.lx, b.ly = x, y
	b.show(b.d.ed.Frame())
}

// swatch is a clickable colour.
type swatch struct {
	widget.BaseWidget
	rect *canvas.Rectangle
	tap  func()
}

func newSwatch(c color.Color, tap func()) *swatch {
	s := &swatch{rect: canvas.NewRectangle(c), tap: tap}
	s.rect.CornerRadius = 13
	s.rect.StrokeColor, s.rect.StrokeWidth = color.Gray{128}, 1
	s.rect.SetMinSize(fyne.NewSize(26, 26))
	s.ExtendBaseWidget(s)
	return s
}

func (s *swatch) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewCenter(s.rect))
}
func (s *swatch) Tapped(*fyne.PointEvent) { s.tap() }
