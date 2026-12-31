# LED Cap

## Download the latest version

[![Latest release](https://img.shields.io/github/v/release/jamalxcode/led-cap?label=latest&style=for-the-badge)](https://github.com/jamalxcode/led-cap/releases/latest)

| | |
|---|---|
| **Android** (12 or newer) | **[⬇ LEDCap.apk](https://github.com/jamalxcode/led-cap/releases/latest/download/LEDCap.apk)** |
| **Mac** (macOS 13 or newer, Apple Silicon or Intel) | **[⬇ LEDCap-mac.zip](https://github.com/jamalxcode/led-cap/releases/latest/download/LEDCap-mac.zip)** |

These links always give you the newest release (now 1.8.1; direct links:
[APK](https://github.com/jamalxcode/led-cap/releases/download/v1.8.1/LEDCap.apk),
[Mac](https://github.com/jamalxcode/led-cap/releases/download/v1.8.1/LEDCap-mac.zip)). Older versions are on the
[Releases](https://github.com/jamalxcode/led-cap/releases) page. Once installed,
both apps can update themselves (see [Updating](#updating)).

---

Native apps for **macOS** and **Android**, written in Go, that control the
full-colour LED display cap that ships with the **CoolLED1248** phone app. Your
text goes from your Mac or Android phone straight to the cap over Bluetooth. No web
page, no web server, no cloud. Both apps go online only when you tap **Check for
updates**.

![The Mac app: a sidebar with eight pages, and the message page with a live LED preview](docs/screenshot.jpg)

## Install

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

## Updating

- **Mac:** choose **LED Cap → Check for Updates…** (or **Check Now** in
  **Settings…**). If there's a newer release it shows
  what's new; **Update and restart** downloads it, checks it, replaces the app
  and reopens it. You only need the Gatekeeper step above once: updates
  installed this way open straight away.
- **Android:** tap **⋮ → Check for updates** (or **Check for updates** on the
  **Settings** tab). If there's a newer release, tap **Update**. The first time, Android
  asks you to allow LED Cap to install apps ("Allow from this source"). Then
  Android's installer asks you to confirm and updates the app. Updating works
  from 1.3.0 on; older Android versions need the APK above once.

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

## What it does

- **Message**: text and emoji, with ready-made colours, any custom colour, or a
  different colour per word. The preview moves the way the cap will. Saved
  messages keep their colours, effect and font. Choosing a colour for **All words**
  clears the colours of single words.
- **Party**: 95 one-tap shows with pictures, a search box, and favourites (tap the
  star).
- **Picture**: PNG, JPEG and animated GIF.
- **Draw**: a pixel editor with pen, eraser, fill, undo and up to 32 animation
  frames. Drawings are saved in the app.
- **Playlist**: shows, saved messages and drawings that change by themselves every
  10 seconds to 5 minutes, in order or shuffled. Sending something yourself
  stops it.
- **Countdown**: 10, 9, 8 … on the cap, timed so that it reaches zero at midnight or
  any time you set, followed by a show you choose. Pick a style: just the last ten
  seconds, or a two-minute New Year sequence (**Times Square**, **Goodbye 2026** or
  **DJ drop**) that starts at 23:59, shows 2027 at 00:00 and celebrates until 00:01.
  Until a sequence starts, other party shows take turns. **Try It Now** rehearses it.

**Connection:** the app remembers your cap. With several caps nearby it asks which
is yours (**Choose Cap…** asks again). If the cap goes out of range or stops
answering, the app reconnects by itself, and a playlist or countdown carries on.
Only effects known to work on your kind of cap are offered.

Playlists and countdowns run from the app, so keep it open and the cap in range. On
Android they also keep running with the screen off, with a notification to stop them.
From 1.8.1, they also carry on if Android closes the app.

## Midnight sequences

| Times Square | Goodbye 2026 | DJ drop |
|---|---|---|
| ![A ball drops beside the seconds, then 2027](docs/midnight-square.gif) | ![2026 loses its lights, then 2027 in gold](docs/midnight-goodbye.gif) | ![Music bars climb, then 2027](docs/midnight-dj.gif) |

These are shortened previews. On the cap a sequence runs from 23:59:00 to 00:01:00 by your
Mac's or phone's clock, with 2027 at 00:00:00:

1. Connect the cap and open **Countdown** (on Android it's on the **Playlist** tab).
2. Choose a **Style** and press **Try It Now** to rehearse: it reaches 2027 in 75 seconds.
3. Set the time to **Midnight** and press **Start Countdown**. Keep the app open and near
   the cap. Party shows, or your own playlist, play until 23:59.

The sequences need an iLed cap. Their timing is tested against a simulated cap, not yet a
real one, so rehearse before the big moment.

## Birthday party

![Every party show on a 32×16 cap, three moments each](docs/party.png)

The **Party** page has 45 ready-made birthday shows, and 50 for New Year (below).
Pick the occasion at the top. Tap one and it's on the cap,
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

Added in 1.5, more animations:

26. **Piñata**: a striped piñata swings, gets hit and bursts into candy
27. **Age candles**: one flickering candle per year on a sprinkled cake (as many as fit)
28. **Bubbles**: bubbles float up, wobble and pop
29. **Party hat**: a bouncing striped hat with a pompom
30. **Sparklers**: sparklers fizzing with flying sparks
31. **Raining presents**: little gifts falling from the sky
32. **Party lights**: two strings of chasing coloured bulbs
33. **Spotlight on name**: a spotlight sweeps across the name, then it lights up in rainbow
34. **Ice cream stack**: two scoops and a cherry drop onto a cone
35. **Balloon pop**: a balloon inflates and pops into confetti and "POP!"
36. **Raining hearts**: falling hearts
37. **Rocket ride**: a rocket zooms through the stars
38. **Name in lights**: the name inside a border of chasing marquee bulbs

And more scrolling messages:

39. **Best day ever!**
40. **Level up!**: "LEVEL UP! AGE 7 UNLOCKED!"
41. **Another year of awesome**: "ANOTHER YEAR OF AWESOME SARA!"
42. **Make some noise!**: with music notes
43. **Happy Birthday in 5 languages**: English, Spanish, French, German, Italian
44. **Party crew**: "SARA'S PARTY CREW!"
45. **Keep calm and eat cake**

## New Year 2027

![Every New Year show on a 32×16 cap, three moments each](docs/newyear.png)

On the **Party** page pick **New Year 2027**. Animations:

1. **Countdown 10…1**: one number a second, then 2027
2. **2026 rolls to 2027**: the 6 rolls over to a 7
3. **Midnight ball drop**: a glittering ball slides down a pole as 5…1 counts down
4. **Clock strikes 12**: the hands reach midnight and the clock flashes
5. **2027 fireworks**: fireworks over the year
6. **City skyline**: fireworks over lit-up buildings
7. **Clinking glasses**: two glasses meet with a splash
8. **Popping bottle**: the bottle shakes, the cork flies, foam runs down
9. **Golden fizz**: golden bubbles rise behind 2027
10. **Gold glitter 2027**: a gleam sweeps over gold digits
11. **Neon sign 2027**: the digits flicker on one by one
12. **Confetti 2027**: confetti falls around the year
13. **Hourglass**: the last sand of 2026 runs out
14. **Calendar page**: DEC 31 tears off to show JAN 1
15. **Loading 2027**: a progress bar that sticks at 99%
16. **Rocket to 2027**: a rocket flies past and reveals the year
17. **Disco ball**: a mirror ball with turning light beams
18. **2027 balloons**: four balloons carry the digits up
19. **Party blower**: a smiley blows a party horn
20. **First sunrise**: the year's first sun rises over the sea

Scrolling messages:

21. **Happy New Year 2027**
22. **Happy New Year + name**: "HAPPY NEW YEAR SARA!"
23. **Bye 2026, hello 2027**
24. **Cheers to 2027**
25. **2027 is my year**: or "2027 IS SARA'S YEAR!"
26. **New Year in 5 languages**: English, Spanish, French, German, Italian
27. **Resolution: more cake**
28. **2027 installed**: "2027 INSTALLED! NO BUGS FOUND"
29. **Midnight kiss**
30. **Let's rock 2027**

Added in 1.7, more animations:

31. **23:59 to 00:00**: a digital clock blinks, then turns over to midnight
32. **Slot machine**: the reels stop on 2, 0, 2, 7: jackpot
33. **Sparkler writes 2027**: a spark draws the digits
34. **Bouncing digits**: the digits drop in and bounce
35. **Pixels fly together**: scattered dots form the year, then scatter again
36. **Code rain**: green code falls and 2027 appears in it
37. **New Year train**: a steam engine pulls the digits past
38. **Tow 2026 away**: a car backs up and drags the old year off
39. **Gift of 2027**: a present opens and the digits fly out
40. **Snowy 2027**: snow falls and settles on the digits
41. **Sky lanterns**: glowing lanterns rise among the stars
42. **Shooting stars**
43. **Lucky coins**: spinning gold coins rain down
44. **Lucky clover**: a four-leaf clover grows, with "GOOD LUCK"
45. **Dance floor**: little dancers on a lit floor
46. **DJ bars 2027**: music bars bounce under the year
47. **Wavy 2027**: the year ripples in rainbow colours
48. **Rainbow tunnel**: rings zoom towards you
49. **Heartbeat line**: a pulse line, a beating heart, then 2027
50. **Two hearts meet**: two hearts join into one

This countdown isn't tied to the clock: it starts when the upload finishes, and the
cap repeats it. For one that is, use the **Countdown** page. For
next year, change `oldYear` and `newYear` in `party/newyear.go`.

The Speed slider sets how fast messages scroll.

## Android

![The Android app: the Message, Party, Draw and Playlist pages](docs/android.png)

The Android app uses the same Go core, compiled with `gomobile`. A small Java shell
does phone Bluetooth and draws text with Android's own fonts, so emoji and every
script work. The Internet permission is used only by **Check for updates**, when
you tap it.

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

The app follows Material 3: it takes its colours from your wallpaper (Material
You) and follows the phone's light or dark mode.

- The bottom bar switches between **Message**, **Party**, **Picture** (photos and
  drawing), **Playlist** (with the countdown) and **Settings**.
- The round button at the bottom right does the page's main job: **Connect**
  until the cap is connected, then **Send** (or **Surprise me** on the Party tab, **Play** on the Playlist tab).
  The first connect asks for the "Nearby devices" permission once. Starting a playlist or countdown asks to show
  notifications: the notification keeps it running with the screen off and has a
  **Stop** button.
- The Bluetooth icon at the top connects or disconnects. The **⋮** menu has
  **Check for updates**, **Bluetooth log** and **About**.
- **Settings** has brightness, speed, screen on/off, the panel size and protocol.
- You can also **share** a picture from your gallery to LED Cap.

## Use (Mac)

The app is laid out like other Mac apps: a sidebar with **Message**, **Party**,
**Picture**, **Draw**, **Playlist**, **Countdown**, **Saved Messages** and **Display**, a
toolbar with the connection status and **Connect** button, and the usual menus. It uses
the system font and follows your accent colour and light or dark mode.

1. Switch the cap on and **fully close the CoolLED1248 phone app**. The cap accepts
   only one Bluetooth connection at a time.
2. Click **Connect** (⌘K). The app finds the cap and reads its panel size.
3. Type a message. Pick a colour (or rainbow) and an effect. The preview shows exactly
   which LEDs will light.
4. Click **Send to Cap**, or press Return or ⌘↩.
5. **Pictures:** on the **Picture** page click **Choose…** (or File → Open
   Picture…, ⌘O), or drop a PNG, JPEG or GIF on the window.
   Pick how it fills the screen: whole picture, fill and crop, or fit the height
   (wide pictures can scroll). Then click **Send to Cap**. Animated GIFs play on the
   cap; long ones are thinned to 32 frames to fit its memory.
6. **Emoji and other scripts:** type them in the message (for example `I ❤️ YOU 😀`).
   Characters the built-in font doesn't have are drawn with macOS's own fonts, so
   emoji show in their real colours and Arabic text is shaped correctly.
7. The **Display** page has brightness, speed and screen on/off (also in the **Cap**
   menu). **Save Message** (⌘S) keeps a message on the **Saved Messages** page,
   stored only on this Mac in the app's preferences.
8. **Settings…** (⌘,) has the panel size, the protocol and updates. ⌘1–⌘8 switch
   pages.

## If nothing shows on the cap

Choose **View → Bluetooth Log** (⌥⌘L) on the Mac, or **⋮ → Bluetooth log** on
Android. It shows every packet
sent and every reply from the cap. **Copy** puts it on the clipboard. The protocol
is chosen automatically from the cap's name (`iLed…` → iLed, `CoolLED…` → CoolLEDX),
and you can change it in Settings.

## Privacy

- The app has no web server and no embedded web page.
- Your text, pictures and settings go only over Bluetooth LE, and only to the cap.
- The one network feature is **Check for updates**, and it runs only when you
  click or tap it. It reads the public release list of this repository on GitHub
  and downloads the Mac zip or the APK from there. It sends nothing about you or
  your cap. The download must match its published SHA-256 and be LED Cap
  (`com.jamalxcode.ledcap`), or it isn't installed. On the Mac its signature
  is checked too. On Android, the system installer checks the signature and asks
  you to confirm.
- Saved messages and settings stay in the app's local preferences.

## Layout

| Path | What |
|---|---|
| `cmd/ledcap/` | The macOS app (Fyne GUI). |
| `protocol/` | Both dialects: CoolLEDX (text, 1-bit planes) and iLed (RGB444 programs, LZSS, CRC32). Unit-tested against reference output. |
| `render/` | Text → pixels (Go Bold font, or macOS CoreText for emoji and other scripts); pictures and GIFs → scaled frames. |
| `session/` | The conversation with a cap: reply framing, uploads with acks, both dialects. Shared by Mac and Android; tested against a simulated cap. |
| `ble/` | Mac Bluetooth: scan and connect, using `tinygo.org/x/bluetooth` (CoreBluetooth). |
| `update/` | Mac Check for Updates: reads the latest GitHub release, verifies and installs the Mac app. (Android: `android/…/Updater.java`.) |
| `party/` | The 45 birthday and 50 New Year shows and the midnight sequences: pixel art, a 3×5 font, animations and banners. |
| `stage/` | Runs the playlist, countdown and midnight sequences against the clock. |
| `art/`, `message/` | Saved drawings and the pixel editor's logic; saved messages. |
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
