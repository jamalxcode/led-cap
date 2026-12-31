# How this project started

A record of the conversation that produced this repo (2026-12-16), built with Claude Code.

## The request

> i got this led display cap that shows text, here is the qr code for the manual page,
> i dont want my text sent outside so i want to build my own, look at the qr and give me an app

A photo of the cap's instruction leaflet was attached. Section 7, "Product App User
Instructions", says to search for "CoolLED1248" in the App Store. It has a 3-in-1 QR
code plus separate iOS and Google Play QR codes.

## What was done

1. **Decoded the QR codes** with OpenCV. The iOS code points to
   `apps.apple.com/cn/app/coolled1248/id1435796557`. That confirmed the cap belongs to
   the CoolLED1248 app family. The other two codes were too blurry in the photo to
   decode.
2. **Researched the Bluetooth protocol.** Two public reverse-engineering efforts were
   read in detail: coolledx-driver (Python) and the iLedClock gist. Their shared
   framing (`01 … 03` with byte escaping), the CoolLEDX text and image upload format,
   and the panel-size field in the advertisement are written up in
   [DESIGN.md](DESIGN.md).
3. **First build: a single-file Web Bluetooth page** (later removed).
4. **The user asked: "build it in go".** It was rebuilt as a Go module:
   - `protocol` package: framing, escaping, chunking, pixel planes, with unit tests
   - `render` package: text to pixels with the embedded Go Bold font
   - `ble` package: `tinygo.org/x/bluetooth`
   - the `ledcap` CLI, with a localhost-only web UI (`ledcap serve`)
5. **The user asked to save the code, the conversation, a README and the design
   discussions in this repository.**
6. **The user asked for "the app link".** The Web Bluetooth page was published on
   GitHub Pages.
7. **The user then asked: "i want it as a go app, not a github page, remove all web
   access, and make it exclusively app based, in go running on my macbook".** So:
   - the GitHub Pages site was deleted,
   - the Web Bluetooth page, the localhost web UI and the CLI were removed,
   - `cmd/ledcap` became a native Fyne GUI, packaged as `LED Cap.app` by
     `scripts/build-mac-app.sh`.
8. **First run on the MacBook.** The app connected to the cap, which reported itself as
   `iLedHat`, 32×16, colour mode 3.
9. **"No, nothing showed."** The CoolLEDX text format doesn't work on the iLedHat. The
   iLed program-upload dialect was implemented (RGB444, LZSS, CRC32, start and data
   packets with acks). It was tested against output from the reference Python code.
   It is chosen automatically for `iLed*` caps, and a Bluetooth log was added to the
   app.
10. **The cap answered but refused the upload (status 3).** The log showed the cap
    really speaks the iLed dialect: it replied to device info and to the start packet.
    The 95 KB scroll animation was too big. The app now uploads the text once as a
    wide picture and lets the cap do the scrolling, which is 1–15 KB.
11. **"Yes, it works."** Confirmed on the iLedHat: the text shows and scrolls.
12. **"can we send images also?"** A Picture section was added: open or drop a PNG,
    JPEG or GIF, choose how it fills the screen, preview it as LEDs, and send it.
    Animated GIFs are sent as animations.
13. **"are emoji's supported also?"** Messages with emoji or other scripts are now
    drawn with macOS CoreText, in full colour.
14. **"Both work."** Pictures, GIFs and emoji confirmed on the iLedHat.
15. **"give me a version for an android app"** The cap logic moved into a shared
    `session` package with a simulated-cap test suite. The Go core was bound for
    Android with gomobile, and a plain-Java Android app (`android/`) was added. It
    has no Internet permission, draws text with Android fonts (emoji), and handles
    pictures, GIFs and sharing from the gallery. Built with
    `scripts/build-android.sh` and checked in the emulator.

## Key decisions and why

| Decision | Reason |
|---|---|
| No network code anywhere | This was the user's requirement. Text should only travel over Bluetooth to the cap. |
| Implement the CoolLEDX dialect | It is the most completely documented, and the one used for scrolling text. |
| Render text locally to 1-bit RGB | That is the format the CoolLEDX protocol expects (7 colours). |
| Native Mac app only (Fyne), no web anywhere | This was the user's explicit request. It also removes the whole web attack surface. |

## Open questions at the time of writing

- Resolved: the `iLedHat` needs the iLed program-upload dialect, with the effect set in
  the graffiti item's mode byte. CoolLEDX-style text does nothing on it. See
  [DESIGN.md → Unknowns](DESIGN.md#unknowns).
16. **"update the github readme with the apk link and the mac link to download"**
    GitHub release v1.0.0 has `LEDCap.apk` and `LEDCap-mac.zip`. The README links
    to `releases/latest/download/…`, so the links always get the newest version.
17. **"add custom graphics and images and text that can be used for a birthday
    party, that can be shown through 1 push of a button for different
    variations, suggest 25 ideas"** The new `party` package has 25 shows: 17
    animations (cake, candles blown out, balloons, confetti, fireworks, gift,
    heartbeat, age, countdown, rainbow, popper, stars, disco, smiley, cupcake,
    dance bars, card) and 8 scrolling banners with name and age. The Birthday
    party card in both apps sends any of them with one tap, and Surprise me picks
    one at random.
18. **"i need an update command on the macos app so i can update form there"**
    Help → Check for Updates… in the Mac app (plus a button under Version and
    updates). It goes online only when clicked, reads the latest GitHub release,
    and if it's newer it downloads the Mac zip, checks its SHA-256, bundle ID and
    signature, replaces the app and relaunches it. Released as v1.2.0.
19. **"add the same update button to the android app , also have the latest
    versions donload links showing first on the readme"** The Android app gets
    a Version and updates card with Check for updates. It checks the release,
    verifies the APK's SHA-256 and package, and installs through Android's
    installer, which asks to confirm. This adds the `INTERNET` and
    `REQUEST_INSTALL_PACKAGES` permissions, used only by that button. The
    README now opens with the latest-release download links and a version badge.
    Released as v1.3.0.
20. **"have the mac app follow macos gui standards and layouts, for the android
    app , give it a modern look but follow android gui standards and layouts"**
    The Mac app gets a sidebar, toolbar, grouped forms, real menus with standard
    shortcuts, a Settings window, the system font and accent colour. The Android
    app moves to Material 3: dynamic colour, a top app bar, bottom navigation, a
    floating action button, chips, dropdowns and snackbars. Released as v1.4.0.
21. **"i like the birthday messages and graphics, add to it 20 more fun birthday
    related choices"** 13 more animations (piñata, age candles, bubbles, party
    hat, sparklers, raining presents, party lights, spotlight, ice cream, balloon
    pop, raining hearts, rocket, name in lights) and 7 more scrolling messages,
    for 45 in all. Released as v1.5.0.
22. **"give me 30 happy new year (2027) ideas for the cap animation"** Built as 30
    ready-made shows: 20 animations and 10 scrolling messages. The Party page gets
    an occasion picker, Birthday or New Year 2027. Released as v1.6.0.
23. **"add 20 more animations for new year"** 20 more animations in
    `party/newyear2.go`, for 50 New Year shows and 95 in all. Released as v1.7.0.
24. **"review the app, how can it be made better? give me 10 suggestions"**, then
    **"do all"** and **"review code for any bugs, issues, locking, hanging, and make
    it robust and quickly recovers"** Automatic reconnect, a cap chooser, playlists,
    a countdown tied to the clock, favourites and search with pictures, a pixel
    editor, custom and per-word colours, a universal Mac build and guarded Android
    signing. A stuck or silent cap is noticed and reconnected. See DESIGN.md.
25. **"i need a sequence that 1 minute long then new year 2027 then 1 minute long …
    tied to the actual clock … give me 5 suggestions"** Suggested Times Square, Rocket
    launch, Champagne, Goodbye 2026 and DJ drop.
26. **"do 1 4 5 and i will choose. if i choose before the time, different sequences
    play until the time starts"** Times Square, Goodbye 2026 and DJ drop on the
    Countdown page, with a preview, a rehearsal button, and party shows until 23:59.
27. **"update readme convo git with links for downloads"** Items 24 to 26 released as
    v1.8.0, with this log, the README and its download links brought up to date.
28. **"do a through review of android app for any issues, locking, recovering in case
    of problems, bugs"** Version 1.8.1: crashes, stuck states and slow recovery fixed,
    and a countdown now survives Android closing the app. See DESIGN.md.
29. **"Publish v1.8.1"** Released.
30. **"i cant find the countdown animations for the new year that actually countdown, put
    them under a new tab named count 27 … and a test switch"** A Count 27 tab in both apps
    with all four countdowns as moving pictures and a Test now switch (version 1.9.0).
31. **"rearrange the interface, remove the birthday parts, make it jsut new year 2027"** The
    birthday shows are gone and Count 27 comes first, followed by the New Year shows.
32. **"make the interface simpler for selection, suggestion 10 changes"** Ten suggestions.
33. **"Build all ten"**, **"make it fast"** All ten changes in both apps, still 1.9.0.
34. **"Publish v1.9.0"** Released, with the README links brought up to date.
