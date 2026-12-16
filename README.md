# led-cap

An offline controller for the full-colour LED display cap that ships with the
**CoolLED1248** phone app. Your text goes from your computer straight to the cap over
Bluetooth. It is never sent to an app, a cloud, or the internet.

Written in Go. It has a command-line tool and a small web UI that runs only on your
own computer.

## Install

You need Go 1.24 or newer.

```bash
go install github.com/jamalxcode/led-cap/cmd/ledcap@latest
```

Or build it from this repo:

```bash
go build -o ledcap ./cmd/ledcap
```

**macOS:** the first time you run it, macOS asks whether your terminal app may use
Bluetooth. Allow it. (System Settings → Privacy & Security → Bluetooth.)
**Linux:** it needs BlueZ.

**Before connecting:** turn the cap on and **fully close the CoolLED1248 phone app**.
The cap accepts only one Bluetooth connection at a time.

## Use

```bash
ledcap scan                                   # find the cap, show its name and panel size
ledcap send "HELLO WORLD"                     # scrolling white text
ledcap send -color rainbow -mode left "PARTY" # one colour per letter
ledcap send -color red -mode static "HI"
ledcap preview "HELLO"                        # draw it in the terminal, no Bluetooth needed
ledcap bright 200                             # 0-255
ledcap speed 180                              # 0-255
ledcap mode laser                             # static left right up down snow picture laser
ledcap off / ledcap on
ledcap serve                                  # web UI at http://127.0.0.1:8737
```

Flags: `-name CoolLEDX` (choose a cap by name or prefix), `-v` (log every Bluetooth
packet), `-height 16 -width 32` (panel size, if the cap doesn't report it), `-thin`
(regular font weight instead of bold), and `-size` (font size in pixels).

Colours: `red green blue yellow cyan magenta white rainbow`. The protocol has one bit
per colour channel, so the cap can show 7 colours plus black.

### Web UI

`ledcap serve` opens a page with live LED preview, colour swatches, effects,
brightness, speed, and saved messages. Saved messages are kept in your browser's local
storage. The server:

- binds only to `127.0.0.1`, and refuses other addresses,
- rejects requests whose `Host` or `Origin` is not localhost, so other websites can't
  drive your cap through your browser,
- serves a page with a strict Content-Security-Policy, so the page can only contact this
  local server.

### Browser-only version (no install)

[`web/ledcap.html`](web/ledcap.html) does the same thing with Web Bluetooth, from a
single file. Open it in Chrome or Edge (desktop or Android), or in the Bluefy browser
on iPhone. A Content-Security-Policy in the file blocks all network access.

## If text doesn't show up right

The protocol was worked out from other people's reverse-engineering, and not every cap
in this family speaks the same dialect. See [docs/DESIGN.md](docs/DESIGN.md#unknowns).

1. Run `ledcap scan`. Note the **name** (for example `CoolLEDX`, `CoolLEDU`, `CoolLEDUX`)
   and the panel size.
2. Run `ledcap -v send "A"` and look at whether the cap replies (lines starting with `←`).
3. If the picture is cut off or garbled, try `-height`/`-width` with the size the scan
   reported.
4. Open an issue with the output of steps 1 and 2.

## Layout

| Path | What |
|---|---|
| `protocol/` | Packet framing, escaping, chunking, pixel planes. Pure Go, unit-tested. |
| `render/` | Text → pixel grid, using the embedded Go Bold font. |
| `ble/` | Bluetooth LE scan and connect, using `tinygo.org/x/bluetooth`. |
| `cmd/ledcap/` | The CLI and the localhost web UI (`ui.html` is embedded). |
| `web/ledcap.html` | Browser-only Web Bluetooth version. |
| `docs/` | Design notes and the conversation this project came from. |

```bash
go test ./...
```

## Credits

Protocol details come from public reverse-engineering work:
[UpDryTwist/coolledx-driver](https://github.com/UpDryTwist/coolledx-driver) (MIT) and
[t1m0thyj's iLedClock gist](https://gist.github.com/t1m0thyj/4445e29c1520ac2764489865ae40da86).
This project is not affiliated with CoolLED.
