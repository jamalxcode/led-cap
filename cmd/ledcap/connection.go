package main

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jamalxcode/led-cap/ble"
	"github.com/jamalxcode/led-cap/stage"
)

// Connecting: the cap used last is remembered and preferred. If the link drops
// without the user asking, the app keeps looking for that cap until it's back
// or the user presses Stop. Everything here runs on the UI goroutine except
// the goroutines it starts; connGen tells a stale one to give up.

func (u *ui) toggleConnection() {
	if u.currentCap() != nil || u.keep {
		u.disconnect()
	} else {
		u.connect()
	}
}

func (u *ui) currentCap() *ble.Cap {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.cap
}

func (u *ui) setCap(c *ble.Cap) {
	u.mu.Lock()
	u.cap = c
	u.mu.Unlock()
	if c == nil {
		u.stage.SetCap(nil)
	} else {
		u.stage.SetCap(stage.ForSession(c.Session))
	}
	u.syncNow()
}

func (u *ui) connect() { u.find(false) }

// chooseCap lists the caps nearby even if one is remembered.
func (u *ui) chooseCap() {
	if u.currentCap() != nil || u.keep {
		u.disconnect()
	}
	u.find(true)
}

func (u *ui) searching(text string) {
	u.status.SetText(text)
	u.setDot(theme.ColorNameWarning)
	u.connectBtn.SetText("Stop")
	u.connectBtn.SetIcon(theme.CancelIcon())
	u.connectBtn.Importance = widget.MediumImportance
	u.connectBtn.Refresh()
}

func (u *ui) find(ask bool) {
	if u.currentCap() != nil || u.keep {
		return
	}
	u.connGen++
	gen := u.connGen
	u.keep = true
	u.searching("Searching for the cap…")
	want := u.prefs.String("capID")
	if ask {
		want = ""
	}
	go func() {
		found, err := ble.Discover(10*time.Second, 2500*time.Millisecond, want)
		fyne.Do(func() {
			if gen != u.connGen {
				return
			}
			switch i := slices.IndexFunc(found, func(f ble.Found) bool { return want != "" && f.ID() == want }); {
			case err != nil:
				u.gaveUp("Couldn't connect: " + err.Error())
			case len(found) == 0:
				u.gaveUp("No cap found. Is it on, and is the phone app closed? The cap allows one connection at a time.")
			case i >= 0:
				u.open(found[i], gen)
			case len(found) == 1 && want == "" && !ask:
				u.open(found[0], gen)
			default:
				u.pickCap(found, gen, want != "")
			}
		})
	}()
}

func (u *ui) gaveUp(why string) {
	u.keep = false
	u.setConnected(false)
	u.status.SetText(why)
}

func (u *ui) pickCap(found []ble.Found, gen int, other bool) {
	slices.SortFunc(found, func(a, b ble.Found) int { return int(b.RSSI) - int(a.RSSI) })
	var d *dialog.CustomDialog
	rows := container.NewVBox()
	picked := false
	for i, f := range found {
		label := f.Name
		if f.HasInfo {
			label += fmt.Sprintf("  ·  %d×%d", f.Panel.Width, f.Panel.Height)
		}
		if i == 0 && len(found) > 1 {
			label += "  ·  strongest signal"
		}
		id := f.ID()
		rows.Add(widget.NewButton(fmt.Sprintf("%s  ·  …%s", label, id[max(0, len(id)-4):]), func() {
			picked = true
			d.Hide()
			if gen == u.connGen {
				u.open(f, gen)
			}
		}))
	}
	note := "Which cap is yours? LED Cap remembers it."
	if other {
		note = "Your usual cap isn't here. Connect to another one?"
	}
	d = dialog.NewCustom("Choose a Cap", "Cancel", container.NewVBox(widget.NewLabel(note), rows), u.w)
	d.SetOnClosed(func() {
		if !picked && gen == u.connGen {
			u.gaveUp("Not connected")
		}
	})
	d.Show()
}

// open connects to a cap that was just found.
func (u *ui) open(f ble.Found, gen int) {
	u.searching("Connecting to " + f.Name + "…")
	go func() {
		c, err := ble.Connect(f)
		if err != nil { // the first try after switching a cap on often fails
			time.Sleep(500 * time.Millisecond)
			c, err = ble.Connect(f)
		}
		fyne.Do(func() {
			if gen != u.connGen {
				if c != nil {
					c.Close()
				}
				return
			}
			if err != nil {
				u.gaveUp("Couldn't connect: " + err.Error())
				return
			}
			u.connected(c)
		})
	}()
}

func (u *ui) connected(c *ble.Cap) {
	c.SetDialect(u.dialect(c.Name))
	c.Log = u.addLog
	c.OnDead = func(error) { fyne.Do(func() { u.lost(c) }) }
	u.prefs.SetString("capID", c.ID())
	info := ""
	if c.HasInfo && c.Panel.Height >= 8 && c.Panel.Height%8 == 0 {
		u.heightEntry.SetText(strconv.Itoa(c.Panel.Height))
		u.widthEntry.SetText(strconv.Itoa(c.Panel.Width))
		u.prefs.SetInt("height", c.Panel.Height)
		u.prefs.SetInt("width", c.Panel.Width)
		info = fmt.Sprintf(" · %d×%d", c.Panel.Width, c.Panel.Height)
	}
	u.setCap(c)
	u.updateModes()
	u.setConnected(true)
	u.status.SetText("Connected to " + c.Name + info)
	u.addLog(fmt.Sprintf("connected to %s%s, protocol %s", c.Name, info, c.Dialect()))
	go u.watch(c)
}

// watch notices a dead link that macOS doesn't announce, such as Bluetooth
// being switched off or the Mac waking up.
func (u *ui) watch(c *ble.Cap) {
	for !c.Closed() {
		if !c.Alive() {
			fyne.Do(func() { u.lost(c) })
			return
		}
		time.Sleep(2 * time.Second)
	}
}

func (u *ui) disconnect() {
	u.connGen++
	ble.StopDiscover()
	u.keep = false
	c := u.currentCap()
	u.setCap(nil)
	u.setNow("", "")
	if c != nil {
		c.Close()
	}
	u.setConnected(false)
	u.status.SetText("Disconnected")
}

// onLost is called by the Bluetooth layer, on its own goroutine.
func (u *ui) onLost(id string) {
	fyne.Do(func() {
		if c := u.currentCap(); c != nil && c.ID() == id && !c.Alive() {
			u.lost(c)
		}
	})
}

// checkAlive notices a dead link after a failed command.
func (u *ui) checkAlive() {
	if c := u.currentCap(); c != nil && !c.Alive() {
		u.lost(c)
	}
}

func (u *ui) lost(c *ble.Cap) {
	if !u.keep || u.currentCap() != c {
		return
	}
	u.addLog("connection lost, looking for the cap again")
	c.Close()
	u.setCap(nil)
	u.setConnected(false)
	u.connGen++
	u.searching("Connection lost. Reconnecting to " + c.Name + "…")
	go u.reconnect(c.ID(), u.connGen)
}

// reconnect keeps looking for one cap. It scans rather than waiting on a
// connection, because the cap announces itself only when it's on and free.
func (u *ui) reconnect(id string, gen int) {
	current := func() bool {
		ok := make(chan bool, 1)
		fyne.Do(func() { ok <- gen == u.connGen })
		return <-ok
	}
	pause := time.Second
	for current() {
		found, _ := ble.Discover(8*time.Second, 8*time.Second, id)
		if !current() {
			return
		}
		if i := slices.IndexFunc(found, func(f ble.Found) bool { return f.ID() == id }); i >= 0 {
			if c, err := ble.Connect(found[i]); err == nil {
				fyne.Do(func() {
					if gen != u.connGen {
						c.Close()
						return
					}
					u.connected(c)
				})
				return
			}
		}
		time.Sleep(pause)
		pause = min(pause*2, 10*time.Second)
	}
}

// do runs a cap command in the background.
func (u *ui) do(fn func(*ble.Cap) error) {
	c := u.currentCap()
	if c == nil {
		return
	}
	go func() {
		if err := fn(c); err != nil {
			fyne.Do(func() {
				u.msg.SetText("Error: " + err.Error())
				u.checkAlive()
			})
		}
	}()
}
