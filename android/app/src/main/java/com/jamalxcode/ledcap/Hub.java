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
    }

    private static Hub instance;

    static Hub get(Context c) {
        if (instance == null) instance = new Hub(c.getApplicationContext());
        return instance;
    }

    final Context ctx;
    final SharedPreferences prefs;
    final Handler main = new Handler(Looper.getMainLooper());
    final ExecutorService worker = Executors.newSingleThreadExecutor(), background = Executors.newSingleThreadExecutor();
    final BleCap ble;
    final Stage stage;
    final List<String> log = new ArrayList<>();
    private Ui ui;
    private boolean left; // the user closed the app

    String status = "Not connected";
    boolean connected, connecting, busy;
    int percent = -1; // upload progress, -1 when it isn't known
    int panelH, panelW;

    byte[] picBytes;
    Picture picture;
    Show partyShow;
    String partyInfo;
    Editor editor;
    String drawingName = "";
    private Bitmap[] thumbs;
    private int thumbH, thumbW;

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

    void attach(Ui u) { ui = u; left = false; }

    void detach(Ui u, boolean finishing) {
        if (ui != u) return;
        ui = null;
        left = finishing;
        if (left && !stage.active()) disconnect();
    }

    private void refresh() { if (ui != null) ui.refresh(); }

    private void stageChanged() {
        PlayService.sync(ctx, this);
        if (left && !stage.active()) disconnect();
        refresh();
    }

    // ---- connection

    void connect(boolean choose) {
        connecting = true;
        connected = false;
        stage.clearCap();
        ble.connect(choose);
        refresh();
    }

    void disconnect() {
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
        if (ui != null) ui.choose(caps); else disconnect();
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
    void send(Upload u, Done done) {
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
                done.done(r);
                refresh();
            });
        });
    }

    void message(String m) { if (ui != null) ui.message(m); }

    int speed() { return prefs.getInt("speed", 128); }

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
    List<String> playlist() { return strings("playlist"); }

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
            return Ledcap.buildParty(v, prefs.getString("partyName", ""), prefs.getString("partyAge", ""), panelH, panelW);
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

    // ---- show pictures for lists

    interface GotThumb { void got(int i, Bitmap b); }

    /** Calls back on the main thread, later if the picture isn't ready. */
    void thumb(int i, GotThumb cb) {
        if (thumbs == null || thumbH != panelH || thumbW != panelW) {
            thumbs = new Bitmap[(int) Ledcap.partyCount()];
            thumbH = panelH;
            thumbW = panelW;
        }
        if (thumbs[i] != null) { cb.got(i, thumbs[i]); return; }
        Bitmap[] into = thumbs;
        int h = panelH, w = panelW;
        background.execute(() -> {
            Bitmap b = LedView.bitmap(Ledcap.partyThumb(i, h, w), w, h, 8);
            main.post(() -> { into[i] = b; cb.got(i, b); });
        });
    }
}
