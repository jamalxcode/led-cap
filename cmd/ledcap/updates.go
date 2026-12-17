package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jamalxcode/led-cap/update"
)

// version is set at build time by scripts/build-mac-app.sh from VERSION.
var version = "dev"

var updating atomic.Bool

func (u *ui) buildMenu() {
	check := fyne.NewMenuItem("Check for Updates…", u.checkForUpdates)
	about := fyne.NewMenuItem("About LED Cap", func() {
		dialog.ShowInformation("LED Cap", "Version "+version+"\n\nControls your LED cap over Bluetooth.\nYour text only ever goes from this Mac to the cap.", u.w)
	})
	u.w.SetMainMenu(fyne.NewMainMenu(fyne.NewMenu("Help", check, about)))
}

func (u *ui) updateRow() fyne.CanvasObject {
	btn := widget.NewButtonWithIcon("Check for updates", theme.DownloadIcon(), u.checkForUpdates)
	note := widget.NewLabel("Version " + version + ". Checking contacts GitHub only when you click; nothing of yours is sent.")
	note.Wrapping = fyne.TextWrapWord
	return container.NewBorder(nil, nil, nil, btn, note)
}

func (u *ui) checkForUpdates() {
	if !updating.CompareAndSwap(false, true) {
		return
	}
	prog := dialog.NewCustomWithoutButtons("Checking for updates…", widget.NewProgressBarInfinite(), u.w)
	prog.Show()
	go func() {
		defer updating.Store(false)
		var c update.Checker
		rel, err := c.Latest(context.Background())
		fyne.Do(func() {
			prog.Hide()
			switch {
			case err != nil:
				dialog.ShowError(err, u.w)
			case !update.Newer(rel.Version, version):
				msg := "You have the latest version (" + version + ")."
				if version == "dev" {
					msg = "This is a development build, so it doesn't update itself. The latest release is " + rel.Version + "."
				}
				dialog.ShowInformation("No update", msg, u.w)
			default:
				u.offerUpdate(rel)
			}
		})
	}()
}

func (u *ui) offerUpdate(rel update.Release) {
	notes := strings.TrimSpace(strings.NewReplacer("**", "", "`", "").Replace(rel.Notes))
	if len(notes) > 600 {
		notes = notes[:600] + "…"
	}
	text := widget.NewLabel("Version " + rel.Version + " is available (you have " + version + ").\n\n" + notes)
	text.Wrapping = fyne.TextWrapWord
	body := container.NewVScroll(text)
	body.SetMinSize(fyne.NewSize(460, 220))
	d := dialog.NewCustomConfirm("Update LED Cap", "Update and restart", "Later", body, func(ok bool) {
		if ok {
			u.installUpdate(rel)
		}
	}, u.w)
	d.Show()
}

func (u *ui) installUpdate(rel update.Release) {
	if !updating.CompareAndSwap(false, true) {
		return
	}
	bar := widget.NewProgressBarInfinite()
	status := widget.NewLabel("Downloading " + rel.Version + "…")
	prog := dialog.NewCustomWithoutButtons("Updating", container.NewVBox(status, bar), u.w)
	prog.Show()
	go func() {
		defer updating.Store(false)
		fail := func(err error) { fyne.Do(func() { prog.Hide(); dialog.ShowError(err, u.w) }) }
		app, err := update.BundlePath()
		if err != nil {
			fail(err)
			return
		}
		dir, err := os.MkdirTemp("", "ledcap-update-")
		if err != nil {
			fail(err)
			return
		}
		var c update.Checker
		zip, err := c.Download(context.Background(), rel, dir)
		if err != nil {
			fail(err)
			return
		}
		fyne.Do(func() { status.SetText("Installing…") })
		unpacked, err := update.Install(zip, app)
		if err != nil {
			if unpacked != "" {
				// Couldn't replace the app in place: show the new one so it
				// can be dragged over the old.
				exec.Command("/usr/bin/open", "-R", unpacked).Run()
				fail(fmt.Errorf("Couldn't replace the app automatically (%v). The new version is shown in Finder: drag it into the folder of your current LED Cap.", err))
				return
			}
			fail(err)
			return
		}
		if err := update.Relaunch(app); err != nil {
			fail(fmt.Errorf("Updated to %s. Quit and reopen LED Cap to use it.", rel.Version))
			return
		}
		fyne.Do(func() {
			status.SetText("Restarting…")
			u.w.Close() // disconnects the cap, then quits
			u.a.Quit()
		})
	}()
}
