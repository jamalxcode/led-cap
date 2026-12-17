# LED Cap

For **macOS** and **Android**.

Native apps, written in Go, that control the full-colour LED display cap that ships
with the **CoolLED1248** phone app. Your text goes from your Mac or Android phone
straight to the cap over Bluetooth. No web page, no web server, no cloud. The Mac
app goes online only when you click **Check for Updates**, and the Android app has
no Internet permission.

![The app: a connection panel, a message box with a live LED preview, colour, effect, and display controls](docs/screenshot.jpg)

## Download

| | |
|---|---|
| **Android** (12 or newer) | [LEDCap.apk](https://github.com/jamalxcode/led-cap/releases/latest/download/LEDCap.apk) |
| **Mac** (Apple Silicon) | [LEDCap-mac.zip](https://github.com/jamalxcode/led-cap/releases/latest/download/LEDCap-mac.zip) |

All versions are on the [Releases](https://github.com/jamalxcode/led-cap/releases) page.

**Android:** open the APK on your phone. Android asks you to allow installing
apps from your browser or file manager the first time.

**Mac:** unzip and move **LED Cap** to Applications. The app isn't notarized by
Apple, so the first time you open it macOS blocks it. To open it anyway, go to
System Settings → Privacy & Security, scroll down and click **Open Anyway**.
Or run this once in Terminal:

```bash
xattr -dr com.apple.quarantine "/Applications/LED Cap.app"
```

Allow Bluetooth when asked. Close the CoolLED1248 app on your phone first, so the
cap is free to connect.

**Updating the Mac app:** choose **Help → Check for Updates…** (or the button under
**Version and updates** at the bottom of the window). If there's a newer release it
shows what's new; **Update and restart** downloads it, checks it, replaces the app
and reopens it. You only need to do the Gatekeeper step above once: updates
installed this way open straight away.

## Build from source (Mac)

You need Go 1.26 or newer and the Xcode command-line tools (`xcode-select --install`).

```bash
git clone https://github.com/jamalxcode/led-cap
cd led-cap
scripts/build-mac-app.sh --install
```

This builds **LED Cap.app** and copies it to `~/Applications`. Open it from Launchpad
or Spotlight. Without `--install`, the app is left in `dist/`.

The first time you press **Connect cap**, macOS asks whether LED Cap may use
Bluetooth. Click Allow. You can change this later in System Settings → Privacy &
Security → Bluetooth.

## Birthday party

![Every party show on a 32×16 cap, three moments each](docs/party.png)

The **Birthday party** card has 25 ready-made shows. Tap one and it's on the cap,
or tap **Surprise me** for a random one. Fill in a name and an age (both optional)
and the scrolling messages use them. Everything is drawn in the app for your
cap's screen size: pixel art, animations, no downloads.

Animations:

1. **Birthday cake**: three candles with flickering flames, plus sparkles
2. **Blow out the candles**: flames flicker, go out in smoke, then "YAY!" with confetti
3. **Balloons**: colourful balloons float up and sway
4. **Confetti**: falling coloured confetti
5. **Fireworks**: rockets launch and burst
6. **Surprise gift**: a box wobbles, the lid pops and a heart rises out
7. **Heartbeat**: a beating heart
8. **Age in lights**: the age in big rainbow digits with twinkles
9. **Countdown 5…1**: big numbers, then fireworks
10. **Rainbow waves**: moving rainbow stripes
11. **Party popper**: the popper bursts streamers across the screen
12. **Starry night**: twinkling stars and a shooting star
13. **Disco floor**: colour tiles that change to the beat
14. **Winking smiley**: a smiley that winks, then grins
15. **Cupcake**: a cupcake with a candle and colour-changing sprinkles
16. **Dance bars**: a bouncing equaliser
17. **Happy Birthday card**: "HAPPY / BIRTHDAY" on two lines with chasing lights

Scrolling messages:

18. **Happy Birthday + name**: cake, "HAPPY BIRTHDAY SARA!" in rainbow, cake
19. **Name is age!**: balloons and "SARA IS 7!" (or "I'M 7 TODAY!")
20. **Make a wish**: stars and sparkles
21. **Let's party!**: party poppers and confetti
22. **Hip hip hooray!**
23. **Birthday royalty**: crowns and "ALL HAIL SARA!"
24. **Cake time!**: cupcakes
25. **Thanks for coming**: hearts, for the end of the party

The Speed slider sets how fast messages scroll.

## Android

![The Android app: message with colour emoji, LED preview](docs/android.png)

The Android app uses the same Go core, compiled with `gomobile`. A small Java shell
does phone Bluetooth and draws text with Android's own fonts, so emoji and every
script work. The app has **no Internet permission**, so Android itself keeps it
offline.

It needs Android 12 or newer. Build it with:

```bash
scripts/build-android.sh
```

This writes `dist/LEDCap.apk`. To install it, either:

- copy it to the phone and open it (allow "install unknown apps" for your file
  manager), or
- run `adb install dist/LEDCap.apk` with the phone connected.

The build needs Go, gomobile, JDK 17, the Android SDK (platform 35) and NDK, and
Gradle. The script finds them in the usual Homebrew and Android Studio places.

On the phone:

- **Connect cap** asks for the "Nearby devices" permission once.
- Everything else works as on the Mac: message, colour, effect, pictures, GIFs,
  brightness, speed, saved messages and the Bluetooth log.
- You can also **share** a picture from your gallery to LED Cap.

## Use (Mac)

1. Switch the cap on and **fully close the CoolLED1248 phone app**. The cap accepts
   only one Bluetooth connection at a time.
2. Click **Connect cap**. The app finds the cap and reads its panel size.
3. Type a message. Pick a colour (or rainbow) and an effect. The preview shows exactly
   which LEDs will light.
4. Click **Send to cap**, or press Return.
5. **Pictures:** click **Choose picture…**, or drop a PNG, JPEG or GIF on the window.
   Pick how it fills the screen: whole picture, fill and crop, or fit the height
   (wide pictures can scroll). Then click **Send picture**. Animated GIFs play on the
   cap; long ones are thinned to 32 frames to fit its memory.
6. **Emoji and other scripts:** type them in the message (for example `I ❤️ YOU 😀`).
   Characters the built-in font doesn't have are drawn with macOS's own fonts, so
   emoji show in their real colours and Arabic text is shaped correctly.
7. Use the sliders for brightness and speed, and the buttons for screen on/off.
   **Save** keeps a message in the list below. That list is stored only on this Mac,
   in the app's preferences.

## If nothing shows on the cap

Open **Protocol and Bluetooth log** at the bottom of the window. It shows every packet
sent and every reply from the cap. **Copy log** puts it on the clipboard. The protocol
is chosen automatically from the cap's name (`iLed…` → iLed, `CoolLED…` → CoolLEDX),
and you can change it there.

## Privacy

- The app has no web server and no embedded web page.
- Your text, pictures and settings go only over Bluetooth LE, and only to the cap.
- The one network feature is **Check for Updates**, and it runs only when you
  click it. It reads the public release list of this repository on GitHub and
  downloads the Mac zip from there. It sends nothing about you or your cap. The
  download must match its published SHA-256, be LED Cap
  (`com.jamalxcode.ledcap`) and have an intact signature, or it isn't installed.
- Saved messages and settings stay in the app's local preferences.

## Layout

| Path | What |
|---|---|
| `cmd/ledcap/` | The macOS app (Fyne GUI). |
| `protocol/` | Both dialects: CoolLEDX (text, 1-bit planes) and iLed (RGB444 programs, LZSS, CRC32). Unit-tested against reference output. |
| `render/` | Text → pixels (Go Bold font, or macOS CoreText for emoji and other scripts); pictures and GIFs → scaled frames. |
| `session/` | The conversation with a cap: reply framing, uploads with acks, both dialects. Shared by Mac and Android; tested against a simulated cap. |
| `ble/` | Mac Bluetooth: scan and connect, using `tinygo.org/x/bluetooth` (CoreBluetooth). |
| `update/` | Check for Updates: reads the latest GitHub release, verifies and installs the Mac app. |
| `party/` | The 25 birthday shows: pixel art, a 3×5 font, animations and banners. |
| `mobile/` | Go API for the Android app (`gomobile bind`). |
| `android/` | Android app (Java, no extra libraries): Bluetooth, screen, text drawing. |
| `scripts/build-android.sh` | Builds `dist/LEDCap.apk`. |
| `scripts/build-mac-app.sh` | Builds and signs `LED Cap.app` (version from `VERSION`), with the Bluetooth usage description macOS requires; also writes `LEDCap-mac.zip` and its `.sha256` for releases. |
| `docs/` | Design notes and the conversation this project came from. |

```bash
go test ./...
```

## Credits

The protocol comes from public reverse-engineering work:
[UpDryTwist/coolledx-driver](https://github.com/UpDryTwist/coolledx-driver) (MIT) and
[t1m0thyj's iLedClock gist](https://gist.github.com/t1m0thyj/4445e29c1520ac2764489865ae40da86).
This project is not affiliated with CoolLED.
