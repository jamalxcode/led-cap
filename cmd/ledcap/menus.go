package main

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func cmdKey(k fyne.KeyName, extra fyne.KeyModifier) fyne.Shortcut {
	return &desktop.CustomShortcut{KeyName: k, Modifier: fyne.KeyModifierShortcutDefault | extra}
}

func item(label string, sc fyne.Shortcut, action func()) *fyne.MenuItem {
	it := fyne.NewMenuItem(label, action)
	it.Shortcut = sc
	return it
}

// buildMenu sets up the standard macOS menu bar. About and Settings… go to
// the LED Cap menu (Fyne moves them), and Check for Updates… is added there too.
func (u *ui) buildMenu() {
	about := fyne.NewMenuItem("About", u.showAbout)
	settings := item("Settings…", cmdKey(fyne.KeyComma, 0), u.showSettings)

	file := fyne.NewMenu("File",
		item("Save Message", cmdKey(fyne.KeyS, 0), func() { u.showPage(messageTitle); u.saveMessage() }),
		item("Open Picture…", cmdKey(fyne.KeyO, 0), func() { u.showPage(pictureTitle); u.choosePicture() }),
		fyne.NewMenuItemSeparator(),
		item("Send to Cap", cmdKey(fyne.KeyReturn, 0), u.sendCurrent),
		fyne.NewMenuItemSeparator(),
		about, settings,
	)
	edit := fyne.NewMenu("Edit",
		item("Cut", cmdKey(fyne.KeyX, 0), func() { u.editShortcut(&fyne.ShortcutCut{Clipboard: u.w.Clipboard()}) }),
		item("Copy", cmdKey(fyne.KeyC, 0), func() { u.editShortcut(&fyne.ShortcutCopy{Clipboard: u.w.Clipboard()}) }),
		item("Paste", cmdKey(fyne.KeyV, 0), func() { u.editShortcut(&fyne.ShortcutPaste{Clipboard: u.w.Clipboard()}) }),
		item("Select All", cmdKey(fyne.KeyA, 0), func() { u.editShortcut(&fyne.ShortcutSelectAll{}) }),
	)
	connect := item("Connect", cmdKey(fyne.KeyK, 0), u.connect)
	choose := fyne.NewMenuItem("Choose Cap…", u.chooseCap)
	disconnect := item("Disconnect", cmdKey(fyne.KeyK, fyne.KeyModifierShift), u.disconnect)
	on := fyne.NewMenuItem("Turn Screen On", func() { u.screen(true) })
	off := fyne.NewMenuItem("Turn Screen Off", func() { u.screen(false) })
	u.capItems = map[string]*fyne.MenuItem{"connect": connect, "disconnect": disconnect, "on": on, "off": off}
	capMenu := fyne.NewMenu("Cap", connect, choose, disconnect, fyne.NewMenuItemSeparator(), on, off)

	keys := []fyne.KeyName{fyne.Key1, fyne.Key2, fyne.Key3, fyne.Key4, fyne.Key5, fyne.Key6, fyne.Key7, fyne.Key8}
	var views []*fyne.MenuItem
	for i, p := range u.pages {
		views = append(views, item(p.title, cmdKey(keys[i], 0), func() { u.showPage(p.title) }))
	}
	views = append(views, fyne.NewMenuItemSeparator(),
		item("Bluetooth Log", cmdKey(fyne.KeyL, fyne.KeyModifierAlt), u.showLog))
	view := fyne.NewMenu("View", views...) // Fyne adds the standard Window menu itself
	help := fyne.NewMenu("Help", fyne.NewMenuItem("LED Cap Help", u.showHelp))

	u.menu = fyne.NewMainMenu(file, edit, capMenu, view, help)
	u.w.SetMainMenu(u.menu)
	u.setMenuConnected(u.currentCap() != nil)
	addAppMenuUpdateItem(u.checkForUpdates)

	// ⌘Return also works while typing in the message field.
	u.w.Canvas().AddShortcut(cmdKey(fyne.KeyReturn, 0).(*desktop.CustomShortcut), func(fyne.Shortcut) { u.sendCurrent() })
}

func (u *ui) setMenuConnected(on bool) {
	if u.capItems == nil {
		return
	}
	u.capItems["connect"].Disabled = on
	u.capItems["disconnect"].Disabled = !on
	u.capItems["on"].Disabled = !on
	u.capItems["off"].Disabled = !on
	u.menu.Refresh()
	addAppMenuUpdateItem(u.checkForUpdates) // Refresh rebuilds the native menu
}

// sendCurrent sends whatever the visible page sends.
func (u *ui) sendCurrent() {
	switch u.page {
	case showsTitle:
		if u.party.last != nil {
			u.showParty(*u.party.last)
		}
	case pictureTitle:
		u.sendPicture()
	case drawTitle:
		u.sendDrawing()
	case messageTitle:
		u.send()
	case savedTitle, displayTitle: // nothing to send here, so send the message
		u.showPage(messageTitle)
		u.send()
	} // Count 27 and Playlist have their own buttons
}

func (u *ui) editShortcut(s fyne.Shortcut) {
	if f, ok := u.w.Canvas().Focused().(fyne.Shortcutable); ok {
		f.TypedShortcut(s)
	}
}

func (u *ui) showAbout() {
	dialog.ShowCustom("", "OK", container.NewVBox(
		widget.NewIcon(theme.ComputerIcon()),
		widget.NewLabelWithStyle("LED Cap", fyne.TextAlignCenter, headingStyle),
		widget.NewLabelWithStyle("Version "+version, fyne.TextAlignCenter, fyne.TextStyle{}),
		widget.NewLabelWithStyle("Controls your LED cap over Bluetooth.\nYour text goes only from this Mac to the cap.", fyne.TextAlignCenter, fyne.TextStyle{}),
	), u.w)
}

func (u *ui) showHelp() {
	dialog.ShowInformation("LED Cap Help", strings.Join([]string{
		"1. Close the CoolLED1248 app on your phone and switch the cap on.",
		"2. LED Cap connects by itself. If not, click Connect in the toolbar (⌘K).",
		"3. On Count 27, click Start for Midnight. ▶ on a countdown tests it now.",
		"4. Shows has the New Year shows. Create has your messages, pictures and drawings.",
		"",
		"Panel size and protocol are in LED Cap → Settings… (⌘,).",
		"If the cap goes out of range, LED Cap reconnects by itself.",
		"If something doesn't show, open View → Bluetooth Log (⌥⌘L) and copy it.",
	}, "\n"), u.w)
}

// showSettings opens the Settings window: panel size, protocol, updates.
func (u *ui) showSettings() {
	if u.settingsWin != nil {
		u.settingsWin.Show()
		u.settingsWin.RequestFocus()
		return
	}
	w := u.a.NewWindow("Settings")
	w.SetFixedSize(true)
	update := widget.NewButton("Check Now", u.checkForUpdates)
	body := container.NewPadded(container.NewVBox(
		section("Cap"),
		group(form(
			widget.NewLabel("Panel height:"), container.NewHBox(sized(u.heightEntry), caption("8, 16, 24 … pixels")),
			widget.NewLabel("Panel width:"), container.NewHBox(sized(u.widthEntry), caption("read from the cap when it connects")),
			widget.NewLabel("Protocol:"), container.NewHBox(u.protoSel),
		)),
		section("Updates"),
		group(form(
			widget.NewLabel("Version:"), widget.NewLabel(version),
			widget.NewLabel(""), container.NewHBox(update),
			widget.NewLabel(""), caption("Checking contacts GitHub only when you click. Nothing of yours is sent."),
		)),
	))
	w.SetContent(container.NewGridWrap(fyne.NewSize(520, body.MinSize().Height), body))
	w.SetCloseIntercept(func() { w.Hide() })
	u.settingsWin = w
	w.Show()
}

// showLog opens the Bluetooth Log window.
func (u *ui) showLog() {
	u.logShown = true
	u.showLogLines()
	if u.logWin != nil {
		u.logWin.Show()
		u.logWin.RequestFocus()
		return
	}
	w := u.a.NewWindow("Bluetooth Log")
	copyBtn := widget.NewButtonWithIcon("Copy", theme.ContentCopyIcon(), func() {
		u.w.Clipboard().SetContent(strings.Join(u.logLines, "\n"))
	})
	clear := widget.NewButton("Clear", func() {
		u.logLines = nil
		u.logView.SetText("")
	})
	w.SetContent(container.NewBorder(nil,
		container.NewPadded(container.NewHBox(caption("What was sent to and received from the cap."), layoutSpacer(), clear, copyBtn)),
		nil, nil, u.logScroll))
	w.Resize(fyne.NewSize(640, 420))
	w.SetCloseIntercept(func() { u.logShown = false; w.Hide() })
	u.logWin = w
	w.Show()
}
