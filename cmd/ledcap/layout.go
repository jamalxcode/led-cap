package main

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Building blocks for a macOS-style window: grouped boxes like System
// Settings, forms with right-aligned labels, pages with a title and the
// primary action at the bottom right.

// fill is a rounded rectangle whose colour follows Light/Dark mode.
type fill struct {
	widget.BaseWidget
	col    func(fyne.ThemeVariant) color.Color
	radius float32
	rect   *canvas.Rectangle
}

func newFill(col func(fyne.ThemeVariant) color.Color, radius float32) *fill {
	f := &fill{col: col, radius: radius, rect: canvas.NewRectangle(color.Transparent)}
	f.rect.CornerRadius = radius
	f.ExtendBaseWidget(f)
	return f
}

func (f *fill) CreateRenderer() fyne.WidgetRenderer {
	f.update()
	return widget.NewSimpleRenderer(f.rect)
}

func (f *fill) update() {
	f.rect.FillColor = f.col(currentVariant())
	f.rect.StrokeColor = theme.Color(theme.ColorNameSeparator)
	if f.radius > 0 {
		f.rect.StrokeWidth = 1
	}
}

func (f *fill) Refresh() {
	f.update()
	f.rect.Refresh()
}

// group is a rounded box holding related controls.
func group(objs ...fyne.CanvasObject) fyne.CanvasObject {
	inner := container.New(layout.NewCustomPaddedLayout(10, 10, 14, 14), container.NewVBox(objs...))
	return container.NewStack(newFill(groupColor, 10), inner)
}

// section is a small heading above a group.
func section(title string) fyne.CanvasObject {
	l := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, headingStyle)
	return container.New(layout.NewCustomPaddedLayout(8, -4, 2, 0), l)
}

// form lays out label/control pairs with the labels right-aligned, as on macOS.
func form(pairs ...fyne.CanvasObject) fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(pairs))
	for i, o := range pairs {
		if i%2 == 0 {
			if s, ok := o.(*widget.Label); ok {
				s.Alignment = fyne.TextAlignTrailing
			}
		}
		objs = append(objs, o)
	}
	return container.New(layout.NewFormLayout(), objs...)
}

func trailing(s string) *widget.Label {
	return widget.NewLabelWithStyle(s, fyne.TextAlignTrailing, fyne.TextStyle{})
}

func caption(s string) *widget.Label {
	l := widget.NewLabel(s)
	l.Wrapping = fyne.TextWrapWord
	l.Importance = widget.LowImportance
	l.SizeName = theme.SizeNameCaptionText
	return l
}

// tag is a caption that stays on one line, for the ends of a slider.
func tag(s string) *widget.Label {
	l := caption(s)
	l.Wrapping = fyne.TextWrapOff
	return l
}

func wide(w float32, o fyne.CanvasObject) fyne.CanvasObject {
	return container.NewGridWrap(fyne.NewSize(w, o.MinSize().Height), o)
}

// pageView is one sidebar destination: title, scrolling body, and a bottom
// bar with the actions on the right (primary action last).
func pageView(title, subtitle string, body fyne.CanvasObject, actions ...fyne.CanvasObject) fyne.CanvasObject {
	st := widget.RichTextStyleHeading
	st.TextStyle = headingStyle
	t := widget.NewRichText(&widget.TextSegment{Text: title, Style: st})
	head := container.NewVBox(container.New(layout.NewCustomPaddedLayout(0, -6, -8, 0), t))
	if subtitle != "" {
		head.Add(caption(subtitle))
	}
	content := container.New(layout.NewCustomPaddedLayout(18, 18, 24, 24),
		container.NewVBox(head, body))
	scroll := container.NewVScroll(content)
	if len(actions) == 0 {
		return scroll
	}
	bar := container.New(layout.NewCustomPaddedLayout(8, 12, 24, 24),
		container.NewHBox(append([]fyne.CanvasObject{layout.NewSpacer()}, actions...)...))
	return container.NewBorder(nil, container.NewVBox(widget.NewSeparator(), bar), nil, nil, scroll)
}

// ledBox shows an LED preview on a black panel, scrolling sideways if wide.
func ledBox(img *canvas.Image) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.Black)
	bg.CornerRadius = 8
	s := container.NewHScroll(container.NewCenter(img))
	s.SetMinSize(fyne.NewSize(480, 140))
	return container.NewStack(bg, container.NewPadded(s))
}

// nav is one sidebar entry.
type nav struct {
	title string
	icon  fyne.Resource
	page  fyne.CanvasObject
}

// area is one sidebar entry. Its pages have a row of buttons to switch between them.
type area struct {
	title string
	icon  fyne.Resource
	pages []string // titles
	last  string   // the page to come back to
}

var shortTitles = map[string]string{showsTitle: "Shows", savedTitle: "Saved"}

// sidebar is a source list: selecting an entry shows the page last used there.
func (u *ui) sidebar() (fyne.CanvasObject, *widget.List) {
	list := widget.NewList(
		func() int { return len(u.areas) },
		func() fyne.CanvasObject {
			return container.NewHBox(widget.NewIcon(theme.HomeIcon()), widget.NewLabel("New Year Shows"))
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			c := o.(*fyne.Container)
			c.Objects[0].(*widget.Icon).SetResource(u.areas[i].icon)
			c.Objects[1].(*widget.Label).SetText(u.areas[i].title)
		})
	list.HideSeparators = true
	list.OnSelected = func(i widget.ListItemID) {
		if u.areas[i].last != u.page {
			u.turnTo(u.areas[i], u.areas[i].last)
		}
	}
	box := container.NewStack(newFill(sidebarColor, 0),
		container.New(layout.NewCustomPaddedLayout(10, 10, 8, 8), list))
	return box, list
}

// turnTo puts a page on screen.
func (u *ui) turnTo(a *area, title string) {
	i := slices.IndexFunc(u.pages, func(p nav) bool { return p.title == title })
	if i < 0 {
		return
	}
	a.last, u.page = title, title
	page := u.pages[i].page
	if len(a.pages) > 1 {
		names := make([]string, len(a.pages))
		for k, p := range a.pages {
			names[k] = p
			if s := shortTitles[p]; s != "" {
				names[k] = s
			}
		}
		row := segments(names, slices.Index(a.pages, title), func(k int) { u.showPage(a.pages[k]) })
		page = container.NewBorder(container.New(layout.NewCustomPaddedLayout(12, 0, 24, 24), container.NewCenter(row)), nil, nil, nil, page)
	}
	u.content.Objects = []fyne.CanvasObject{page}
	u.content.Refresh()
	u.clockShown(title == countTitle)
	u.showsShown(title == showsTitle)
}

// segments is a row of buttons with one chosen.
func segments(names []string, on int, pick func(int)) *fyne.Container {
	row := container.NewHBox()
	for i, n := range names {
		b := widget.NewButton(n, func() { pick(i) })
		if i == on {
			b.Importance = widget.HighImportance
		}
		row.Add(b)
	}
	return row
}

// sidebarLayout keeps the sidebar a fixed width and full height.
type sidebarLayout struct{ width float32 }

func (l sidebarLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(l.width, size.Height))
	objs[1].Move(fyne.NewPos(l.width, 0))
	objs[1].Resize(fyne.NewSize(1, size.Height))
	objs[2].Move(fyne.NewPos(l.width+1, 0))
	objs[2].Resize(fyne.NewSize(size.Width-l.width-1, size.Height))
}

func (l sidebarLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[2].MinSize()
	return fyne.NewSize(l.width+1+m.Width, m.Height)
}

func layoutSpacer() fyne.CanvasObject { return layout.NewSpacer() }

// currentVariant tells Light from Dark by the theme's own background, so the
// boxes always match the theme in use.
func currentVariant() fyne.ThemeVariant {
	r, g, b, _ := theme.Color(theme.ColorNameBackground).RGBA()
	if (r+g+b)/3 < 0x8000 {
		return theme.VariantDark
	}
	return theme.VariantLight
}
