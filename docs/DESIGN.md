# Design notes

## Goal

Control a CoolLED1248-compatible LED cap without the vendor app, so the text you
display never leaves your devices. No accounts or analytics. Your content only
travels over Bluetooth between your device and the cap. The single exception to "no
network" is the Mac app's user-initiated update check (see below).

## Where the protocol came from

The cap's manual (section 7.1) points to the **CoolLED1248** app. The iOS QR code in
the manual decodes to `https://apps.apple.com/cn/app/coolled1248/id1435796557`. That
app family has been reverse-engineered in public:

| Source | Covers |
|---|---|
| [UpDryTwist/coolledx-driver](https://github.com/UpDryTwist/coolledx-driver) (Python, MIT) | "CoolLEDX" signs: framing, text, image, animation, mode, speed, brightness, on/off, panel size in the advertisement |
| [t1m0thyj iLedClock gist](https://gist.github.com/t1m0thyj/4445e29c1520ac2764489865ae40da86) | "iLedClock" devices from the same app (v2.7.9): same framing, but a different program-upload format (CRC32, LZSS, RGB444) |

Both use the same Bluetooth service and the same byte framing. That confirms the
framing is shared across the app family. This project implements the **CoolLEDX**
dialect because it is the best documented for scrolling text.

## Protocol summary (CoolLEDX dialect)

**GATT:** service `0xFFF0`, characteristic `0xFFF1` (write + notify).

**Advertisement manufacturer data** (company ID stripped):
`[0..5] MAC · [6] height · [7..8] width (big-endian) · [9] colour mode (0 mono, 1 seven-colour, 2 RGB) · [10] firmware`

**Frame:**
```
01 | escape( len_hi len_lo | cmd args... ) | 03
escape: 01 → 02 05, 02 → 02 06, 03 → 02 07
```
Example: brightness 128 → raw `08 80` → frame `01 00 02 06 08 80 03`.

**Commands:**

| cmd | meaning | args |
|---|---|---|
| `02` | text upload | chunked (below) |
| `03` | image upload | chunked |
| `04` | animation upload | chunked |
| `06` | effect | 1 static, 2 left, 3 right, 4 up, 5 down, 6 snow, 7 picture, 8 laser |
| `07` | speed | 0–255 |
| `08` | brightness | 0–255 |
| `09` | screen | 1 on, 0 off |
| `23` | init | `01` |

**Chunked uploads.** The payload is split into 128-byte pieces. Each piece is one frame:
```
cmd | 00 | total_len(u16) | chunk_index(u16) | chunk_len(u8) | data | xor
```
`xor` is the XOR of every byte after `cmd`. The sender waits for a notification
before sending the next chunk.

**Text payload:**
```
24×00 | text_len(u8) | 80 bytes (0x30 per char, rest 00) | pixel_len(u16) | pixels
```
Only the text's length and its pixels are sent, never the characters themselves.

**Pixels:** three 1-bit planes, R then G then B. Each plane is column-major. Within a
column, every 8 rows make one byte, with the top row in the most significant bit.
So the height must be a multiple of 8.

## Architecture decisions

- **Go, as asked.** There is one static binary and no runtime to install.
  `tinygo.org/x/bluetooth` covers macOS (CoreBluetooth), Linux (BlueZ) and Windows
  (WinRT) with one API.
- **Rendering happens on your machine.** Text is drawn with the Go Bold TTF, which is
  embedded in `golang.org/x/image`, so there's no dependency on system fonts. The
  rendering is thresholded to on/off pixels, and the capital-letter band is centred
  vertically. Text narrower than the panel is centred horizontally.
- **Writes are 20-byte pieces, without response, with a 15 ms gap.** That fits the
  default BLE MTU on every platform. The cap reassembles frames using the 01…03
  markers.
- **Acks:** after each text chunk we wait up to 1.5 s for any notification, then
  continue anyway. The reference driver does the same and doesn't parse the reply.
- **Native macOS app only, using [Fyne](https://fyne.io).** It started as a CLI with a
  localhost web UI and a Web Bluetooth page. The user asked for an app that runs only
  on their MacBook with no web access, so all of that was removed:
  - no HTTP server, no HTTP client, no HTML,
  - the GitHub Pages site was deleted.
- **App bundle.** `scripts/build-mac-app.sh` writes an `Info.plist` with
  `NSBluetoothAlwaysUsageDescription`, which macOS requires before an app can use
  CoreBluetooth, and signs the bundle ad-hoc.
- **Local state only.** Saved messages, colour, effect and panel size go in Fyne
  preferences, which stay on the Mac.
- **Threading.** Bluetooth work runs in goroutines. UI updates go back to the main
  thread via `fyne.Do`.

## Unknowns

**First real-hardware result (2026-12-16):** the cap advertises as **`iLedHat`**, with a
32×16 panel and **colour mode 3**. The coolledx-driver docs list only modes 0–2. The
`iLed` name prefix also matches the iLedClock device in t1m0thyj's gist, which uses
the program-upload dialect: cmd `02` start + cmd `03` data, CRC32, LZSS and RGB444
pixels. If CoolLEDX-style text doesn't show, that dialect is the next thing to
implement.

**Confirmed working on the iLedHat (2026-12-16)** with the approach below.

**Result:** CoolLEDX-style text showed nothing on the iLedHat. So the app now also
speaks the **iLed dialect**, and picks it automatically for any cap whose name starts
with `iLed`. You can override this under Advanced → Protocol. In the iLed dialect:

- the app renders the text on the Mac into RGB444 frames,
- the text is sent once as a graffiti (picture) item as wide as the text, with the
  effect in the item's mode byte (1 static, 2 left, 3 right, …) and the speed slider
  in its speed byte, so the cap animates it itself,
- first try on hardware: a 95 KB Mac-rendered scroll animation was refused with start
  status 3 (probably too big). Now a scroll is 1–15 KB. If the cap refuses a wide
  picture, the app falls back to a 16-frame animation rendered on the Mac,
- the frames are LZSS-compressed, checksummed with the app's CRC32 variant, and
  uploaded as a start packet plus acknowledged data packets,
- brightness is cmd `04` and screen on/off is cmd `05`.

CRC, LZSS, the start packet and the data packets are checked byte for byte against the
reference Python implementation (`protocol/testdata/iled_vectors.txt`).
Advanced → Protocol and Bluetooth log shows every packet and the cap's replies.

Device-info reply (`1F`) from the iLedHat, decoded as far as is known: power on,
brightness 0xCC, package size 4096 (bytes 19–20), then `00 20 00 10` (32×16) and
the name `iLedHat`.

These haven't been checked on real hardware yet:

1. **The hat's dialect.** The leaflet calls it a "full-colour display hat". If it
   advertises as `CoolLEDU`, `CoolLEDUX` or `CoolLEDM` rather than `CoolLEDX`, the
   upload format may differ: coolledx-driver notes these families use different
   protocols. The framing and simple commands are likely the same. The app shows the name in the Connection panel.
2. **Colour depth.** The CoolLEDX format is 1 bit per channel (7 colours). If the hat
   reports colour mode 2 (full RGB), it may accept a richer format (the iLedClock
   dialect uses RGB444, LZSS and CRC32). If basic text works, this could be added
   later.
3. **Panel size.** It's read from the advertisement when present. Otherwise it defaults
   to 16×32 and can be overridden with `-height`/`-width`.

## Pictures and emoji

Both confirmed working on the iLedHat (2026-12-16).

- **Pictures** (PNG, JPEG, GIF) are scaled with Catmull-Rom to the panel and kept in
  full colour (RGB444 on the cap). There are three fits: contain, cover, and fit height
  (stays wide, so the cap's own scroll effects work).
  - A still picture is one graffiti item, with the effect in its mode byte.
  - An animated GIF becomes an animation item with per-frame delays. Frames are
    composited, respecting GIF disposal, and thinned evenly to at most 32 frames, with
    the total time kept. A 95 KB upload was refused earlier, so if the cap refuses an
    animation, the app retries with half the frames.
- **Emoji / any script:** the Go font has no emoji. When a message has a character the
  Go font lacks, the text is drawn with **CoreText** (via cgo) into a bitmap, using
  Helvetica plus the Mac's automatic font fallback, so Apple Color Emoji and Arabic
  shaping are included.
  - Text is drawn in the chosen colour; rainbow gives each character its own colour.
  - Anti-aliased edges are sharpened: dim pixels turn off, and pixels in a pure colour
    snap to full brightness. The emoji keep their shading.
  - On iLed caps, all text is now sent as a full-colour picture, so plain text and
    emoji go the same way.

## Android

- **The Go core is shared.** `session/` holds everything about talking to a cap
  (reply reassembly, request/reply matching, start and data uploads, retries,
  dialects) behind a one-method `Transport` interface. On the Mac it wraps tinygo
  bluetooth; on Android it wraps `BluetoothGatt`. `session_test.go` runs the
  uploads against a fake iLedHat, including write-with-response being refused,
  static crop, and a refused animation being halved.
- **gomobile bind** builds `mobile/` into an `.aar` (arm64, arm, x86_64; API 31+).
  Java calls the Go `Cap` from a worker thread. Go calls back into Java's
  `writeChunk`, which waits for `onCharacteristicWrite` before returning, so writes
  are flow-controlled without fixed sleeps.
- **Text on Android** is drawn with Android's `Canvas`, which gives colour emoji,
  Arabic shaping and any installed script. The RGBA bitmap then goes to Go's
  `FrameFromRGBA`, the same sharpening step the Mac's CoreText path uses.
- **Pictures:** PNG, JPEG and GIF are decoded in Go. HEIC and WebP are decoded by
  Android, re-encoded as PNG, and then passed to Go.
- **Privacy:** the manifest declares `BLUETOOTH_SCAN` (with
  `neverForLocation`) and `BLUETOOTH_CONNECT`, plus `INTERNET` and
  `REQUEST_INSTALL_PACKAGES`, which only Check for updates uses (see below).
  Until 1.2 there was no `INTERNET` permission at all. It was added in 1.3 at the
  user's request for in-app updates.
- **Dependencies:** Java, no Kotlin. Until 1.3 it used only platform APIs. From
  1.4 it uses Material Components and AndroidX AppCompat, so the UI can follow
  Material 3 (see "App layouts" below). Neither adds a permission or any network
  use.
- **Checked in the emulator:** launch, layout, colour emoji rendering, and
  choosing and animating a GIF. Bluetooth itself needs a real phone.

## Birthday party shows

- **`party/` is shared Go code**, so Mac and Android get the same shows: 45 for birthdays and, from 1.6, New Year (30 shows, 50 from 1.7). Each preset has an `Occasion`, and both apps show one occasion at a time (a pop-up menu on the Mac, a segmented button on Android). The year is two constants in `newyear.go`. Each preset carries an emoji icon that the Android buttons use; the Mac buttons are text only, since Fyne can't draw colour emoji.
  Everything is drawn in code for the panel's size: pixel-art sprites
  (designed for 16-high panels and scaled up on taller ones), a 3×5 pixel font
  that fits two lines on a 16-high cap, and the app's normal font for big text.
- **Animations** are up to 32 frames, built as one iLed animation item
  (`Show.Send` → `SendPicture`). Each fits well under the size the cap refused
  before (tests check below 40 KB for a 32×16 panel). If a bigger panel's cap
  refuses one anyway, the session halves the frames.
- **Scrolling messages** are one wide picture: sprites and words placed side by
  side. The cap scrolls them itself (graffiti item with the scroll mode), the
  same way as text, so they're small and smooth.
- **One tap:** the button builds the show for the current panel size and the
  name and age, previews it, and sends it when a cap is connected. On Android,
  names are drawn with the Go font, so use Latin letters there. On the Mac,
  emoji and any script work.

## Mac updates

- **Only on request.** LED Cap → Check for Updates… (and Check Now in
  Settings). There's no background or startup check, so the app never goes online
  unless you click.
- **What it contacts.** `api.github.com/repos/jamalxcode/led-cap/releases/latest`
  for the newest tag and its assets. Downloads are accepted only from
  `github.com/jamalxcode/led-cap/releases/download/`. No text, settings or
  device info is sent.
- **Checks before installing.**
  1. The zip's SHA-256 must match the release's `LEDCap-mac.zip.sha256`.
  2. The bundle ID must be `com.jamalxcode.ledcap`.
  3. `codesign --verify --deep --strict` must pass.
  The checksum guards against corrupt downloads. It isn't a separate trust
  anchor: both files come from the same release.
- **Swap.**
  1. Unpack next to the installed app, on the same volume.
  2. Rename the old bundle aside, then rename the new one into place. If the
     second rename fails, put the old one back.
  3. Relaunch with a detached `sh` that waits for the old process to exit and
     then `open`s the app.
  If the folder isn't writable, the new app is revealed in Finder to drag over.
  Files fetched by Go aren't quarantined, so Gatekeeper doesn't block the update.
- **Version.** `VERSION` goes into the binary (`-X main.version`) and into
  `Info.plist`. A `go run` build is "dev" and never updates itself.

## Android updates

- **Same rules as the Mac.** It runs only when you tap the button, contacts the
  same GitHub release API, and accepts downloads only from this repository's
  release downloads.
- **Checks.**
  1. `LEDCap.apk` must match `LEDCap.apk.sha256`.
  2. `getPackageArchiveInfo` must report the package `com.jamalxcode.ledcap`.
- **Install.** The APK goes to Android's `PackageInstaller` session
  (`UpdateReceiver` gets the status). Android shows its own confirmation, and
  refuses any APK not signed with the same key as the installed app. The first
  update needs "Allow from this source" for LED Cap; the app offers a button to
  that settings page.
- **Plain Java.** The HTTP code uses `HttpURLConnection` rather than Go: Go's
  resolver on Android has no `/etc/resolv.conf` to read.
- **Version.** `VERSION` sets `versionName`, and `versionCode` is
  major·10000 + minor·100 + patch. `LEDCAP_VERSION=x.y.z
  scripts/build-android.sh` overrides it (used to build an older-numbered test
  copy).
- **Signing.** The APKs are debug-signed with this Mac's debug keystore. Updates
  only install if each release is built with the same keystore.

## App layouts (1.4)

The user asked for the Mac app to follow macOS conventions, and for Android to
look modern while following Android's.

**Mac (Fyne).**
- A sidebar (Message, Party, Picture, Saved Messages, Display), a toolbar
  with a status dot and one Connect/Disconnect button, and a status bar with
  upload progress. Each page has a bold title, grouped boxes with right-aligned
  form labels, and its main action at the bottom right, as in System Settings.
- Real menus with standard shortcuts: File (Save ⌘S, Open Picture ⌘O, Send ⌘↩),
  Edit, Cap (Connect ⌘K, Disconnect ⇧⌘K, screen on/off), View (pages ⌘1–5,
  Bluetooth Log ⌥⌘L), Help. About, Check for Updates… and Settings… (⌘,) are in
  the app menu. Settings and the log are separate windows.
- `theme.go` uses macOS colours and sizes (13 pt text), the system accent colour
  (read through cgo from `NSColor.controlAccentColor`), and the system font
  SF Pro, loaded from `/System/Library/Fonts` at run time and not shipped.
- SF is a variable font and Fyne can't pick its bold weight, so headings are
  marked with a private text style and drawn with Fyne's bold font. Everything
  else, buttons included, uses SF regular, as macOS does.
- Fyne can't add items to the app menu, so `appmenu_darwin.m` adds Check for
  Updates… after About and renames About to "About LED Cap".
- `go test -tags uishots ./cmd/ledcap -run TestWindowShots` renders every page in
  light and dark to `$UI_SHOTS`. The `uishots` tag swaps in a stand-in `ble`
  package, because tinygo bluetooth creates a CoreBluetooth manager at start-up
  and macOS kills a test binary that has no Bluetooth permission.

**Android (Material 3).**
- `Theme.Material3.DayNight` with dynamic colour (Material You), edge to edge.
- A top app bar (status as the subtitle, a Bluetooth connect button, a ⋮ menu
  with Check for updates, Bluetooth log, About), bottom navigation (Message,
  Party, Picture, Settings), and an extended floating action button for the
  page's main action (Connect, then Send; Surprise me on Party).
- Outlined text fields, exposed dropdown menus instead of spinners, filter chips
  with colour swatches, a Material switch, sliders, tonal buttons, cards on
  Settings, snackbars with Undo for deleting a saved message, and Material
  dialogs for updates and the log.
- Layouts are XML (`res/layout`), with Material icons as vector drawables.

## Version 1.8: staying connected, playlists, drawing

**Never hang, recover quickly.** A Bluetooth write can block for ever if the link dies at
the wrong moment, and macOS doesn't announce it when Bluetooth is switched off. So:

- `session.writeChunk` gives up after 5 s, or at once when the session is aborted.
- A failed write, or no answer after three tries, makes the session *dead*: it closes
  (everything queued fails immediately) and `OnDead` tells the app to drop the link and
  reconnect. An upload stops after 50 repeat requests.
- The Mac app also checks every 2 s that the link is alive, and `ble.Connect` always
  returns within 20 s.
- To reconnect, the Mac scans for the remembered cap, because the cap only advertises when
  it's on and free. Android uses `autoConnect`, which costs little battery.
- `connGen` on the Mac makes results from an abandoned attempt harmless.

**Stage** (`stage/`) is one goroutine that runs the playlist and the countdown for both
apps. While no cap is connected it waits. It works from the wall clock in 200 ms steps, so
sleep or a clock change can't leave it stuck.

**Countdown timing.** The cap plays a program once it has the last packet, so
`SendTimed` uploads early and delays the packets so that the last one arrives at zero minus
ten seconds. The upload rate is measured from earlier uploads. If there's too little time
for ten numbers it starts lower. About 4 s after zero the chosen show replaces the
countdown, before the program loops. *Not yet confirmed on the real cap: whether it
tolerates the short waits between packets, and any delay before it starts playing.*

**Sequences** (`party/midnight.go`) last two minutes, but the cap holds only 32 frames, so
they are sent in parts. The five timed parts cover −60 s to +10 s, and one part holds the
last ten seconds and the year, so nothing has to be sent at midnight itself. The
celebration parts are ordinary looping shows. A late part joins at the right second
(`Part.From`), and a part that would delay the midnight one is left out. Each timed part
holds its last frame a little, so a late successor doesn't make it start again. *Whether
the cap keeps playing while it receives the next part is not yet confirmed.*

**Colours** are names, `rainbow` or `#RRGGBB`, per message or per word. Soft edges snap to
the custom colour they belong to (`render.snap`); 1-bit caps get the nearest of 7 colours.

**Signing.** Android only installs an update signed with the same key as the installed app.
All releases use the key Android Studio made on the author's Mac. The build script now keeps
its own copy in `~/Library/Application Support/LED Cap signing/`, and fails if the APK's
certificate isn't the published one. Back that folder up: without it, phones would have to
uninstall and reinstall. It must never be in this repository.

## Version 1.8.1: Android review

- **Reconnecting takes turns** between a direct try (10 s), a waiting one (60 s) and a
  search (10 s). After Bluetooth is switched off and on, Android forgets the kind of
  address a cap has, and only a search finds it again.
- **Surviving a restart.** The time of a running countdown or playlist is saved. If
  Android ends the app, the service restarts it, goes straight to the remembered cap
  and carries on. Playlists older than 12 hours are not resumed.
- **Pictures** are read on their own threads, so one that never arrives blocks nothing.
  Android decodes everything but GIFs: scaled down if huge, and the right way up. A
  long GIF only keeps the frames that are used.
- **Updates** can be cancelled, show progress and give up on a stalled connection.
- **Screen rebuilds** (rotation, dark mode) keep the cap chooser and the picture.
- **Limits:** messages of 300 characters, picture files of 50 MB. A panel size applies
  once typing stops, so it no longer crops a drawing halfway.
- **Android 12:** sharing a picture and installing an update used a call that only
  exists from Android 13.

Tested with two emulators, one acting as an iLed cap over Bluetooth: dropped links,
Bluetooth off and on, a frozen and a silent cap, the app killed mid-countdown, and
5,500 random taps. Not tested on Android 12 to 14.

## Version 1.9: Count 27

The countdowns moved from the Playlist page (Android) and the Countdown page (Mac) to a
**Count 27** tab, with a moving preview of each instead of a menu. Android's bottom bar
allows five tabs, so Settings became a button in the top bar.

The **▶** on a tile runs that countdown right away: 75 seconds to zero for a sequence, 20
for the plain one. A test puts a countdown that's already set aside and sets it again when
the test ends or is stopped, on Android also after the app was closed.

**New Year only.** The 45 birthday shows, the age field and the occasion switch are gone
(they remain in v1.8.1). Eight neutral ones, such as Confetti and Fireworks, stay in
`party/warmups.go`, unlisted, to fill the time before a countdown without showing 2027
early. Playlists and favourites skip shows that no longer exist. Both apps now open on
Count 27.

**Simpler choosing.** Ten changes, in both apps:

- One big button sets the countdown for midnight; the time and the next show are under More.
- `party/groups.go` sorts the shows into five groups plus a Best list; a test checks that
  every show is in exactly one group. Favourites always come first.
- Tiles move. `Show.Clip` picks at most 20 moments (40 for a message) from the first 70% of
  a show, since most end with the same 2027. One timer turns all tiles, only those on screen.
- The "on the cap now" bar's Stop ends a test or playlist, or sends a dark screen. It has no
  Stop while the countdown for midnight is waiting or running.
- Three tabs instead of five. The app looks for the cap when it opens; Android asks for the
  Bluetooth permission this way only once.
