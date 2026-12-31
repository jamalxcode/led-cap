package com.jamalxcode.ledcap;

import android.content.Context;
import android.content.SharedPreferences;
import android.graphics.Bitmap;
import android.os.Handler;
import android.os.Looper;
import android.text.format.DateFormat;

import com.jamalxcode.ledcap.core.ledcap.Cap;
import com.jamalxcode.ledcap.core.ledcap.Drawings;
import com.jamalxcode.ledcap.core.ledcap.Editor;
import com.jamalxcode.ledcap.core.ledcap.Ledcap;
import com.jamalxcode.ledcap.core.ledcap.Panel;
import com.jamalxcode.ledcap.core.ledcap.Picture;
import com.jamalxcode.ledcap.core.ledcap.Progress;
import com.jamalxcode.ledcap.core.ledcap.Show;
import com.jamalxcode.ledcap.core.ledcap.Stage;
import com.jamalxcode.ledcap.core.ledcap.Tracks;

import org.json.JSONArray;

import java.text.SimpleDateFormat;
import java.util.ArrayList;
import java.util.Date;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * What outlives the screen: the connection, the playlist and countdown, saved
 * things and unsaved work. The activity comes and goes (dark mode, rotation,
 * leaving the app) and attaches here as the {@link Ui}. Main thread only,
 * except where noted.
 */
final class Hub implements BleCap.Listener {
    interface Ui {
        void refresh();             // connection, busy or stage changed
        void message(String text);
        void choose(List<BleCap.Found> caps);
        void pictureChanged();
    }

    private static Hub instance;

    static Hub get(Context c) {
        if (instance == null) {
            instance = new Hub(c.getApplicationContext());
            instance.restore();
        }
        return instance;
    }

    final Context ctx;
    final SharedPreferences prefs;
    final Handler main = new Handler(Looper.getMainLooper());
    final ExecutorService worker = Executors.newSingleThreadExecutor(), background = Executors.newSingleThreadExecutor();
    /** Reading a picture from another app can hang (a cloud drive without a connection), so it never blocks anything else. */
    private final ExecutorService reading = Executors.newCachedThreadPool();
    final BleCap ble;
    final Stage stage;
    final List<String> log = new ArrayList<>();
    private Ui ui;
    private boolean left; // the user closed the app
    private List<BleCap.Found> choices; // caps to choose from, until the user has
    boolean restoring; // bringing back a countdown or playlist after Android ended the app
    private int plays, arms;
    String now = ""; // what the user put on the cap last, "" when it's stopped
    int nowShow = -1; // its number if it's a show
    private String lastWarm = "";

    String status = "Not connected";
    boolean connected, connecting, busy;
    int percent = -1; // upload progress, -1 when it isn't known
    int panelH, panelW;

    byte[] picBytes;
    Picture picture;
    String pictureError;
    private int picReads, picGen;
    Show partyShow;
    String partyInfo;
    Editor editor;
    String drawingName = "";
    private Bitmap[][] clips;
    private int clipH, clipW;
    private final ExecutorService drawing = Executors.newSingleThreadExecutor(); // so previews don't wait for the tiles

    private Hub(Context c) {
        ctx = c;
        prefs = c.getSharedPreferences("ledcap", Context.MODE_PRIVATE);
        panelH = prefs.getInt("height", 16);
        panelW = prefs.getInt("width", 32);
        ble = new BleCap(c, prefs, this);
        stage = Ledcap.newStage(() -> main.post(this::stageChanged));
        Drawings d = Ledcap.loadDrawings(prefs.getString("draft", ""));
        editor = d.size() > 0 ? d.edit(0, panelH, panelW) : Ledcap.newEditor(panelH, panelW);
        drawingName = prefs.getString("draftName", "");
    }

    void attach(Ui u) {
        ui = u;
        left = false;
        if (choices != null) u.choose(choices); // the question was open when the screen was rebuilt
    }

    boolean active() { return stage.active() || restoring; }

    void detach(Ui u, boolean finishing) {
        if (ui != u) return;
        ui = null;
        left = finishing;
        if (left && !active()) disconnect();
    }

    private void refresh() { if (ui != null) ui.refresh(); }

    private void stageChanged() {
        String warm = stage.warm();
        if (stage.playing() || stage.armed() && testing() || !warm.equals(lastWarm) && !warm.isEmpty()) { now = ""; nowShow = -1; } // it replaced what the user sent
        lastWarm = warm;
        if (!restoring && !stage.armed() && testing()) testEnded();
        SharedPreferences.Editor e = prefs.edit();
        if (!restoring && !stage.armed()) e.remove("armedAt");
        if (!restoring && !stage.playing()) e.remove("playingAt");
        e.apply();
        PlayService.sync(ctx, this);
        if (left && !active()) disconnect();
        refresh();
    }

    // ---- connection

    void connect(boolean choose) {
        choices = null;
        connecting = true;
        connected = false;
        stage.clearCap();
        ble.connect(choose);
        refresh();
    }

    void disconnect() {
        choices = null;
        ble.disconnect();
        stage.clearCap();
        connected = connecting = false;
        status = "Disconnected";
        refresh();
    }

    @Override public void onStatus(String t) { status = t; refresh(); }

    @Override public void onChoose(List<BleCap.Found> caps) {
        status = "Choose a cap";
        refresh();
        choices = caps;
        if (ui != null) ui.choose(caps); else if (left) disconnect();
    }

    void choose(BleCap.Found f) {
        choices = null;
        ble.choose(f);
    }

    @Override public void onConnected(String name, Panel p) {
        String info = "";
        if (p != null) {
            setPanel((int) p.getHeight(), (int) p.getWidth());
            info = " · " + panelW + "×" + panelH;
        }
        if (ble.cap() == null) return;
        connected = true;
        connecting = false;
        applyDialect();
        prefs.edit().putString("dialect", ble.cap().dialect()).apply();
        status = "Connected to " + name + info;
        onLog("connected to " + name + info + ", protocol " + ble.cap().dialect());
        stage.setCap(ble.cap());
        PlayService.sync(ctx, this);
        refresh();
    }

    @Override public void onLost() {
        connected = false;
        connecting = true;
        stage.clearCap();
        status = "Connection lost. Reconnecting…";
        onLog("connection lost, reconnecting");
        PlayService.sync(ctx, this);
        refresh();
    }

    @Override public void onDisconnected(String why) {
        choices = null;
        connected = connecting = false;
        stage.clearCap();
        status = why;
        refresh();
        if (ui != null) ui.message(why);
    }

    /** Any thread. */
    @Override public void onLog(String line) {
        String l = new SimpleDateFormat("HH:mm:ss.SSS ", Locale.US).format(new Date())
                + (line.length() > 200 ? line.substring(0, 200) + "…" : line);
        main.post(() -> {
            log.add(l);
            while (log.size() > 300) log.remove(0);
        });
    }

    void applyDialect() {
        int p = prefs.getInt("proto", 0);
        Cap c = ble.cap();
        if (c != null) c.setDialect(p == 1 ? "iled" : p == 2 ? "coolledx" : "auto");
    }

    /** The connected cap's protocol, or the one to expect. */
    String dialect() {
        Cap c = ble.cap();
        if (c != null) return c.dialect();
        int p = prefs.getInt("proto", 0);
        return p == 1 ? "iled" : p == 2 ? "coolledx" : prefs.getString("dialect", "iled");
    }

    void setPanel(int h, int w) {
        if (h == panelH && w == panelW) return;
        panelH = h;
        panelW = w;
        prefs.edit().putInt("height", h).putInt("width", w).apply();
        Drawings d = Ledcap.loadDrawings("");
        d.put("", editor);
        editor = d.edit(0, h, w);
    }

    // ---- sending

    interface CapCall { void call(Cap c) throws Exception; }
    interface Upload { void go(Cap c, Progress p) throws Exception; }
    interface Done { void done(String error); }

    void run(CapCall fn) {
        Cap c = ble.cap();
        if (c == null) return;
        worker.execute(() -> {
            try { fn.call(c); } catch (Exception e) { onLog("error: " + e.getMessage()); }
        });
    }

    /** Sends something the user picked; that takes over from the playlist. */
    void send(String what, int show, Upload u, Done done) {
        Cap c = ble.cap();
        if (c == null || busy) return;
        stage.stop();
        busy = true;
        percent = 0;
        refresh();
        worker.execute(() -> {
            String err = null;
            try {
                u.go(c, (i, n) -> main.post(() -> { if (busy) { percent = (int) (100 * i / Math.max(n, 1)); refresh(); } }));
            } catch (Exception e) {
                err = String.valueOf(e.getMessage());
                onLog("send failed: " + err);
            }
            String r = err;
            main.post(() -> {
                busy = false;
                percent = -1;
                if (r == null) { now = what; nowShow = show; }
                done.done(r);
                refresh();
            });
        });
    }

    void message(String m) { if (ui != null) ui.message(m); }

    /** The Stop button of the "on the cap now" bar. It never cancels the countdown for midnight. */
    void stopNow() {
        if (stage.armed() && testing()) disarm();
        else if (stage.playing()) stopPlaying();
        else {
            Show dark = Ledcap.blankShow(panelH, panelW);
            send("", -1, (c, p) -> c.sendShow(dark, 128, p), err -> { if (err != null) message("Couldn't stop: " + err); });
        }
    }

    int speed() { return prefs.getInt("speed", 128); }

    // ---- playlist and countdown

    private static final int[] SECONDS = {15, 30, 60, 120, 300, 600};

    void play(Done done) {
        int want = ++plays;
        int every = Math.min(Math.max(prefs.getInt("every", 2), 0), SECONDS.length - 1);
        tracks(playlist(), (t, err) -> {
            if (want != plays) { done.done(null); return; } // changed or stopped meanwhile
            try {
                if (err != null) throw new Exception(err);
                stage.play(t, SECONDS[every], prefs.getBoolean("shuffle", false));
                prefs.edit().putLong("playingAt", System.currentTimeMillis()).apply();
                done.done(null);
            } catch (Exception e) {
                done.done(String.valueOf(e.getMessage()));
            }
        });
    }

    void stopPlaying() { plays++; stage.stop(); }

    String afterRef() {
        String ref = prefs.getString("cdThen", "");
        return ref.isEmpty() || gone(ref) ? "party:nyfireworks" : ref;
    }

    /** A show from before 1.9 that the app no longer has. */
    private static boolean gone(String ref) { return ref.startsWith("party:") && Ledcap.partyIndex(ref.substring(6)) < 0; }

    /** The countdown for midnight becomes another one, also while a test has put it aside. */
    void restyle(int style) { if (realAt() > 0) prefs.edit().putInt("realStyle", style).apply(); }

    /** Whether the countdown that's running is a test. */
    boolean testing() { return prefs.getBoolean("armedTest", false); }

    /** When the countdown that a test interrupted is due, or 0. */
    long realAt() { return prefs.getLong("realAt", 0); }

    /** A test is over: go back to the countdown that was set before it. */
    private void testEnded() {
        long at = realAt();
        prefs.edit().remove("armedTest").remove("realAt").apply();
        if (at < System.currentTimeMillis() + 6000) return;
        restoring = true; // keeps the service, which can't be started again from the background
        arm(at, prefs.getInt("realStyle", 0), false, err -> {
            restoring = false;
            stageChanged();
            message(err != null ? err : "Your countdown for " + clock(at) + " is set again.");
        });
    }

    /**
     * Starts a countdown; style 0 is the plain 10…1, then come the sequences.
     * A test puts a countdown that's already set aside, and it comes back afterwards.
     */
    void arm(long at, int style, boolean test, Done done) {
        int want = ++arms;
        tracks(List.of(afterRef()), (t, err) -> {
            if (want != arms) { done.done(null); return; }
            try {
                if (err != null) throw new Exception(err);
                SharedPreferences.Editor e = prefs.edit();
                if (!test) e.remove("realAt");
                else if (stage.armed() && !testing()) e.putLong("realAt", stage.atMillis()).putInt("realStyle", prefs.getInt("armedStyle", 0));
                if (style <= 0 || style > Ledcap.sequenceCount()) stage.arm(at, panelH, panelW, t);
                else stage.armSequence(style - 1, at, panelH, panelW, t);
                e.putLong("armedAt", at).putInt("armedStyle", style).putBoolean("armedTest", test).apply();
                done.done(null);
            } catch (Exception e) {
                done.done(String.valueOf(e.getMessage()));
            }
        });
    }

    void disarm() { arms++; stage.disarm(); }

    /** Stops everything, also a countdown that a test put aside. */
    void stopAll() {
        prefs.edit().remove("realAt").apply();
        stopPlaying();
        disarm();
    }

    /** Android ended the app while something was running: carry on where it was. */
    private void restore() {
        long now = System.currentTimeMillis(), at = prefs.getLong("armedAt", 0), since = prefs.getLong("playingAt", 0);
        boolean test = testing() && at > now + 6000;
        int style = prefs.getInt("armedStyle", 0);
        if (!test && realAt() > 0) { // closed during a test that's over by now
            at = realAt();
            style = prefs.getInt("realStyle", 0);
        }
        boolean arm = at > now + 6000, play = since > now - 12 * 3600_000L && !playlist().isEmpty();
        if (!arm && !play) {
            prefs.edit().remove("armedAt").remove("playingAt").remove("armedTest").remove("realAt").apply();
            return;
        }
        restoring = true;
        onLog("carrying on after a restart");
        int[] left = {(arm ? 1 : 0) + (play ? 1 : 0)};
        Done one = err -> {
            if (err != null) onLog("couldn't carry on: " + err);
            if (--left[0] == 0) { restoring = false; stageChanged(); }
        };
        if (arm) arm(at, style, test, one);
        if (play) play(one);
        if (ctx.checkSelfPermission(android.Manifest.permission.BLUETOOTH_CONNECT) == android.content.pm.PackageManager.PERMISSION_GRANTED) ble.resume();
    }

    // ---- pictures

    private static final int MAX_FILE = 50 << 20, MAX_SIDE = 2048;

    /** Reads a picture another app offers. Only the latest one counts. */
    void loadPicture(android.net.Uri uri, int fit) {
        int want = ++picReads;
        picture = null;
        picBytes = null;
        pictureError = "Opening…";
        if (ui != null) ui.pictureChanged();
        main.postDelayed(() -> {
            if (want != picReads || picBytes != null || !"Opening…".equals(pictureError)) return;
            pictureError = "Still waiting for the picture. If it's stored online, check the connection or choose another.";
            if (ui != null) ui.pictureChanged();
        }, 10000);
        reading.execute(() -> {
            byte[] all = null;
            String err = null;
            try (java.io.InputStream in = ctx.getContentResolver().openInputStream(uri)) {
                if (in == null) throw new Exception("the file can't be read");
                java.io.ByteArrayOutputStream out = new java.io.ByteArrayOutputStream();
                byte[] buf = new byte[65536];
                for (int n; (n = in.read(buf)) > 0; ) {
                    out.write(buf, 0, n);
                    if (out.size() > MAX_FILE) throw new Exception("it's larger than 50 MB");
                    if (want != picReads) return;
                }
                all = shrink(out.toByteArray());
            } catch (Exception | OutOfMemoryError e) {
                err = "Couldn't open the picture: " + e.getMessage();
            }
            byte[] got = all;
            String m = err;
            main.post(() -> {
                if (want != picReads) return;
                picBytes = got;
                pictureError = m;
                if (got != null) renderPicture(fit); else if (ui != null) ui.pictureChanged();
            });
        });
    }

    /** Lets Android decode everything but GIFs: it reads more formats, turns phone photos upright, and scales huge ones down. */
    private static byte[] shrink(byte[] b) {
        if (b.length > 3 && b[0] == 'G' && b[1] == 'I' && b[2] == 'F') return b;
        try {
            Bitmap bm = android.graphics.ImageDecoder.decodeBitmap(android.graphics.ImageDecoder.createSource(java.nio.ByteBuffer.wrap(b)), (d, info, src) -> {
                d.setAllocator(android.graphics.ImageDecoder.ALLOCATOR_SOFTWARE);
                int side = Math.max(info.getSize().getWidth(), info.getSize().getHeight());
                if (side > MAX_SIDE) d.setTargetSampleSize((side + MAX_SIDE - 1) / MAX_SIDE);
            });
            java.io.ByteArrayOutputStream png = new java.io.ByteArrayOutputStream();
            bm.compress(Bitmap.CompressFormat.PNG, 100, png);
            bm.recycle();
            return png.toByteArray();
        } catch (java.io.IOException e) {
            return b; // the Go core says what's wrong with it
        }
    }

    /** Scales the picture to the panel in the background; only the latest request counts. */
    void renderPicture(int fit) {
        byte[] bytes = picBytes;
        if (bytes == null) return;
        int gen = ++picGen, h = panelH, w = panelW;
        background.execute(() -> {
            Picture p = null;
            String err = null;
            try {
                p = Ledcap.loadPicture(bytes, h, w, fit);
            } catch (Exception e) {
                err = "Couldn't use the picture: " + e.getMessage();
            }
            Picture r = p;
            String m = err;
            main.post(() -> {
                if (gen != picGen || bytes != picBytes) return;
                picture = r;
                pictureError = m;
                if (ui != null) ui.pictureChanged();
            });
        });
    }

    // ---- saved things

    List<Message> messages() {
        List<Message> l = new ArrayList<>();
        try {
            JSONArray a = new JSONArray(prefs.getString("saved", "[]"));
            for (int i = 0; i < a.length(); i++) l.add(Message.parse(a.get(i)));
        } catch (Exception ignored) { }
        return l;
    }

    void saveMessages(List<Message> l) {
        JSONArray a = new JSONArray();
        for (Message m : l) a.put(m.json());
        prefs.edit().putString("saved", a.toString()).apply();
    }

    Drawings drawings() { return Ledcap.loadDrawings(prefs.getString("drawings", "")); }
    void saveDrawings(Drawings d) { prefs.edit().putString("drawings", d.save()).apply(); }

    void saveDraft() {
        Drawings d = Ledcap.loadDrawings("");
        d.put(drawingName, editor);
        prefs.edit().putString("draft", d.save()).putString("draftName", drawingName).apply();
    }

    Set<String> favourites() { return new LinkedHashSet<>(strings("favourites")); }
    List<String> playlist() {
        List<String> l = strings("playlist");
        l.removeIf(Hub::gone);
        return l;
    }

    List<String> strings(String key) {
        List<String> l = new ArrayList<>();
        try {
            JSONArray a = new JSONArray(prefs.getString(key, "[]"));
            for (int i = 0; i < a.length(); i++) l.add(a.getString(i));
        } catch (Exception ignored) { }
        return l;
    }

    void saveStrings(String key, Iterable<String> l) {
        JSONArray a = new JSONArray();
        for (String s : l) a.put(s);
        prefs.edit().putString(key, a.toString()).apply();
    }

    // ---- references: "party:id", "msg:{json}" or "art:name"

    String title(String ref) {
        String v = ref.substring(ref.indexOf(':') + 1);
        if (ref.startsWith("party:")) {
            long i = Ledcap.partyIndex(v);
            return i < 0 ? v : Ledcap.partyIcon(i) + "  " + Ledcap.partyTitle(i);
        }
        return ref.startsWith("msg:") ? "💬  " + Message.parse(v).text : "🎨  " + v;
    }

    /** Builds what a reference stands for; null if it's gone. */
    Show build(String ref) throws Exception {
        String v = ref.substring(ref.indexOf(':') + 1);
        if (ref.startsWith("party:")) {
            if (Ledcap.partyIndex(v) < 0) return null;
            return Ledcap.buildParty(v, prefs.getString("partyName", ""), panelH, panelW);
        }
        if (ref.startsWith("msg:")) {
            Message m = Message.parse(v);
            return m.render(panelH, panelW).show(m.effect, panelW);
        }
        Drawings d = drawings();
        long i = d.find(v);
        return i < 0 ? null : d.show(i, panelH, panelW);
    }

    private Tracks tracks(List<String> refs) throws Exception {
        Tracks t = Ledcap.newTracks();
        for (String r : refs) {
            Show s = build(r);
            if (s != null) t.add(title(r), s, speed());
        }
        return t;
    }

    interface GotTracks { void got(Tracks t, String error); }

    /** Builds tracks off the main thread (a long playlist takes a moment) and calls back on it. */
    void tracks(List<String> refs, GotTracks cb) {
        background.execute(() -> {
            Tracks t = null;
            String err = null;
            try { t = tracks(refs); } catch (Exception e) { err = String.valueOf(e.getMessage()); }
            Tracks r = t;
            String m = err;
            main.post(() -> cb.got(r, m));
        });
    }

    String clock(long millis) { return DateFormat.getTimeFormat(ctx).format(new Date(millis)); }

    // ---- moving pictures of the shows, for lists

    interface GotClip { void got(Bitmap[] b); }

    /** Calls back on the main thread, later if the pictures aren't drawn yet. */
    void clip(int i, GotClip cb) {
        if (clips == null || clipH != panelH || clipW != panelW) {
            clips = new Bitmap[(int) Ledcap.partyCount()][];
            clipH = panelH;
            clipW = panelW;
        }
        if (clips[i] != null) { cb.got(clips[i]); return; }
        Bitmap[][] into = clips;
        int h = panelH, w = panelW;
        drawing.execute(() -> {
            Bitmap[] b = into[i]; // another list may have asked for it first
            if (b == null) {
                try {
                    Show s = Ledcap.partyClip(i, h, w);
                    b = new Bitmap[(int) s.previewFrames()];
                    for (int k = 0; k < b.length; k++) b[k] = LedView.bitmap(s.previewPixels(k), w, h, Math.max(1, Math.min(5, 160 / w)));
                } catch (Exception e) {
                    onLog("picture: " + e.getMessage());
                    return;
                }
            }
            Bitmap[] done = b;
            into[i] = done;
            main.post(() -> cb.got(done));
        });
    }
}
