package com.jamalxcode.ledcap;

import android.Manifest;
import android.app.Activity;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.net.Uri;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.text.Editable;
import android.text.TextWatcher;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.view.inputmethod.EditorInfo;
import android.widget.AdapterView;
import android.widget.ArrayAdapter;
import android.widget.Button;
import android.widget.CheckBox;
import android.widget.EditText;
import android.widget.GridLayout;
import android.widget.HorizontalScrollView;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.SeekBar;
import android.widget.Spinner;
import android.widget.TextView;

import com.jamalxcode.ledcap.core.ledcap.Cap;
import com.jamalxcode.ledcap.core.ledcap.Image;
import com.jamalxcode.ledcap.core.ledcap.Ledcap;
import com.jamalxcode.ledcap.core.ledcap.Panel;
import com.jamalxcode.ledcap.core.ledcap.Picture;
import com.jamalxcode.ledcap.core.ledcap.Show;

import org.json.JSONArray;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.text.SimpleDateFormat;
import java.util.ArrayList;
import java.util.Date;
import java.util.List;
import java.util.Locale;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public class MainActivity extends Activity implements BleCap.Listener {
    private static final int REQ_PERMS = 1, REQ_PICTURE = 2;
    private static final String[] EFFECTS = {"Scroll left", "Scroll right", "Scroll up", "Scroll down", "Static", "Snowflake", "Picture", "Laser"};
    private static final String[] EFFECT_KEYS = {"left", "right", "up", "down", "static", "snow", "picture", "laser"};
    private static final String[] FITS = {"Fit whole picture", "Fill screen (crop)", "Fit height (for scrolling)"};
    private static final int ACCENT = 0xFF4DA3FF;

    private final Handler main = new Handler(Looper.getMainLooper());
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private SharedPreferences prefs;
    private BleCap ble;

    private TextView status, msg, picInfo, logView;
    private Button connectBtn, disconnectBtn, sendBtn, sendPicBtn;
    private EditText text, heightEdit, widthEdit;
    private Spinner colorSpin, effectSpin, picEffectSpin, fitSpin, protoSpin;
    private CheckBox thin;
    private ImageView preview, picPreview;
    private ProgressBar progress;
    private SeekBar bright, speed;
    private LinearLayout savedBox, logBox;
    private final List<View> needsCap = new ArrayList<>();
    private final List<String> logLines = new ArrayList<>();

    private Picture picture;
    private Bitmap[] picFrames;
    private int picGen;
    private byte[] picBytes;
    private int panelH = 16, panelW = 32;
    private EditText partyName, partyAge;
    private TextView partyInfo;
    private ImageView partyPreview;
    private Bitmap[] partyFrames;
    private Show partyShow;
    private int partyGen;
    private volatile boolean partyBusy;

    // ------------------------------------------------------------------ layout

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        prefs = getSharedPreferences("ledcap", MODE_PRIVATE);
        ble = new BleCap(this, this);
        panelH = prefs.getInt("height", 16);
        panelW = prefs.getInt("width", 32);

        LinearLayout root = vbox();
        root.setPadding(dp(14), dp(14), dp(14), dp(14));
        ScrollView scroll = new ScrollView(this);
        scroll.addView(root);
        scroll.setOnApplyWindowInsetsListener((v, insets) -> {
            android.graphics.Insets i = insets.getInsets(WindowInsets.Type.systemBars() | WindowInsets.Type.ime());
            v.setPadding(i.left, i.top, i.right, i.bottom);
            return WindowInsets.CONSUMED;
        });
        setContentView(scroll);

        TextView title = label("LED Cap", 24);
        title.setTypeface(Typeface.DEFAULT_BOLD);
        root.addView(title);
        root.addView(small("Runs on this phone only. Your text and pictures go over Bluetooth to the cap, nowhere else. The app goes online only when you tap Check for updates."));

        // connection
        LinearLayout conn = card(root, "Connection");
        status = label("Not connected. Close the CoolLED1248 app, switch the cap on, then Connect.", 15);
        conn.addView(status);
        connectBtn = button("Connect cap", true, v -> connect());
        disconnectBtn = button("Disconnect", false, v -> { ble.disconnect(); setConnected(false); status.setText("Disconnected"); });
        conn.addView(row(connectBtn, disconnectBtn));

        // message
        LinearLayout m = card(root, "Message");
        text = new EditText(this);
        text.setSingleLine(true);
        text.setHint("Type your message… emoji welcome 😀");
        text.setText(prefs.getString("lastText", "HELLO"));
        text.setImeOptions(EditorInfo.IME_ACTION_SEND);
        text.setOnEditorActionListener((v, id, e) -> { if (ble.connected()) sendText(); return true; });
        text.addTextChangedListener(new TextWatcher() {
            public void beforeTextChanged(CharSequence s, int a, int c, int d) { }
            public void onTextChanged(CharSequence s, int a, int c, int d) { }
            public void afterTextChanged(Editable s) { refreshPreview(); }
        });
        m.addView(text);
        colorSpin = spinner(TextRenderer.COLOR_NAMES, prefs.getInt("color", 0), this::refreshPreview);
        effectSpin = spinner(EFFECTS, prefs.getInt("effect", 0), null);
        m.addView(row(small("Colour"), colorSpin, small("Effect"), effectSpin));
        thin = new CheckBox(this);
        thin.setText("Thin font");
        thin.setOnCheckedChangeListener((v, c) -> refreshPreview());
        m.addView(thin);
        preview = ledView();
        m.addView(hscroll(preview));
        sendBtn = button("Send to cap", true, v -> sendText());
        Button save = button("Save", false, v -> saveMessage());
        m.addView(row(sendBtn, save));
        needsCap.add(sendBtn);
        progress = new ProgressBar(this, null, android.R.attr.progressBarStyleHorizontal);
        progress.setVisibility(View.GONE);
        m.addView(progress);
        msg = small("");
        m.addView(msg);

        // birthday party
        LinearLayout pt = card(root, "Birthday party");
        pt.addView(small("25 ready-made shows. One tap and it's on the cap. Name and age are used by the scrolling messages."));
        partyName = new EditText(this);
        partyName.setHint("Name (optional)");
        partyName.setSingleLine(true);
        partyName.setText(prefs.getString("partyName", ""));
        partyAge = new EditText(this);
        partyAge.setHint("Age");
        partyAge.setInputType(android.text.InputType.TYPE_CLASS_NUMBER);
        partyAge.setMinEms(3);
        partyAge.setText(prefs.getString("partyAge", ""));
        LinearLayout nameRow = row(partyName, partyAge);
        partyName.setLayoutParams(new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        pt.addView(nameRow);
        partyPreview = ledView();
        pt.addView(hscroll(partyPreview));
        partyInfo = small("Tap a show. Not connected? Tapping still previews it here.");
        pt.addView(partyInfo);
        pt.addView(button("🎲 Surprise me", true, v -> showParty((int) (Math.random() * Ledcap.partyCount()))));
        pt.addView(sectionLabel("Animations"));
        GridLayout anims = grid();
        pt.addView(anims);
        pt.addView(sectionLabel("Scrolling messages"));
        GridLayout banners = grid();
        pt.addView(banners);
        String[] icons = {"🎂", "🕯️", "🎈", "🎊", "🎆", "🎁", "❤️", "✨", "⏱️", "🌈", "🎉", "🌟", "🪩", "😉", "🧁", "🎵", "💌",
                "🎂", "🎈", "⭐", "🎉", "🙌", "👑", "🧁", "💖"};
        for (int i = 0; i < Ledcap.partyCount(); i++) {
            int k = i;
            Button pb = button((i < icons.length ? icons[i] + " " : "") + Ledcap.partyTitle(i), false, v -> showParty(k));
            pb.setTextSize(13);
            GridLayout.LayoutParams lp = new GridLayout.LayoutParams(GridLayout.spec(GridLayout.UNDEFINED), GridLayout.spec(GridLayout.UNDEFINED, 1f));
            lp.width = 0;
            lp.setMargins(dp(2), dp(2), dp(2), dp(2));
            (Ledcap.partyIsBanner(i) ? banners : anims).addView(pb, lp);
        }

        // picture
        LinearLayout pc = card(root, "Picture");
        pc.addView(small("PNG, JPEG or animated GIF, scaled to the cap's screen. You can also share a picture to LED Cap from your gallery."));
        fitSpin = spinner(FITS, prefs.getInt("fit", 0), this::renderPicture);
        pc.addView(row(button("Choose picture…", false, v -> choosePicture()), fitSpin));
        picInfo = small("No picture yet.");
        pc.addView(picInfo);
        picPreview = ledView();
        pc.addView(hscroll(picPreview));
        picEffectSpin = spinner(EFFECTS, 4, null);
        sendPicBtn = button("Send picture", true, v -> sendPicture());
        needsCap.add(sendPicBtn);
        pc.addView(row(sendPicBtn, small("Effect (still pictures)"), picEffectSpin));

        // display
        LinearLayout d = card(root, "Display");
        bright = seek(prefs.getInt("bright", 128));
        speed = seek(prefs.getInt("speed", 128));
        d.addView(row(small("Brightness"), bright));
        d.addView(row(small("Speed"), speed));
        bright.setOnSeekBarChangeListener(onStop(v -> { prefs.edit().putInt("bright", v).apply(); run(c -> c.brightness(v)); }));
        speed.setOnSeekBarChangeListener(onStop(v -> { prefs.edit().putInt("speed", v).apply(); run(c -> c.speed(v)); }));
        Button on = button("Screen on", false, v -> run(c -> c.power(true)));
        Button off = button("Screen off", false, v -> run(c -> c.power(false)));
        d.addView(row(on, off));
        needsCap.add(bright); needsCap.add(speed); needsCap.add(on); needsCap.add(off);

        // saved
        LinearLayout sv = card(root, "Saved messages");
        sv.addView(small("Stored only on this phone. Tap to use, long-press to delete."));
        savedBox = vbox();
        sv.addView(savedBox);
        drawSaved();

        // advanced
        LinearLayout adv = card(root, "Advanced");
        heightEdit = numberEdit(panelH);
        widthEdit = numberEdit(panelW);
        adv.addView(row(small("Panel height"), heightEdit, small("width"), widthEdit));
        TextWatcher sizeWatch = new TextWatcher() {
            public void beforeTextChanged(CharSequence s, int a, int c, int e) { }
            public void onTextChanged(CharSequence s, int a, int c, int e) { }
            public void afterTextChanged(Editable s) { readPanel(); refreshPreview(); renderPicture(); }
        };
        heightEdit.addTextChangedListener(sizeWatch);
        widthEdit.addTextChangedListener(sizeWatch);
        protoSpin = spinner(new String[]{"Auto (from the cap's name)", "iLed (iLedHat…)", "CoolLEDX"}, prefs.getInt("proto", 0), this::applyDialect);
        adv.addView(row(small("Protocol"), protoSpin));
        logBox = vbox();
        logBox.setVisibility(View.GONE);
        logView = small("");
        logView.setTypeface(Typeface.MONOSPACE);
        logView.setTextIsSelectable(true);
        logBox.addView(logView);
        adv.addView(row(button("Show Bluetooth log", false, v -> logBox.setVisibility(logBox.getVisibility() == View.VISIBLE ? View.GONE : View.VISIBLE)),
                button("Copy log", false, v -> copyLog())));
        adv.addView(logBox);

        // updates
        LinearLayout up = card(root, "Version and updates");
        up.addView(small("Version " + Updater.currentVersion(this) + ". Checking contacts GitHub only when you tap; nothing of yours is sent."));
        Updater updater = new Updater(this);
        up.addView(row(button("Check for updates", false, v -> updater.check())));

        setConnected(false);
        refreshPreview();
        handleShare(getIntent());
    }

    @Override protected void onNewIntent(Intent i) {
        super.onNewIntent(i);
        handleShare(i);
    }

    @Override protected void onDestroy() {
        ble.disconnect();
        worker.shutdownNow();
        super.onDestroy();
    }

    // ------------------------------------------------------------------ connection

    private void connect() {
        String[] perms = {Manifest.permission.BLUETOOTH_SCAN, Manifest.permission.BLUETOOTH_CONNECT};
        for (String p : perms) {
            if (checkSelfPermission(p) != PackageManager.PERMISSION_GRANTED) {
                requestPermissions(perms, REQ_PERMS);
                return;
            }
        }
        enable(connectBtn, false);
        ble.connect();
    }

    @Override public void onRequestPermissionsResult(int code, String[] perms, int[] res) {
        if (code != REQ_PERMS) return;
        for (int r : res) {
            if (r != PackageManager.PERMISSION_GRANTED) {
                status.setText("LED Cap needs the Nearby devices permission to talk to the cap.");
                return;
            }
        }
        connect();
    }

    @Override public void onStatus(String t) { main.post(() -> status.setText(t)); }

    @Override public void onConnected(String name, Panel panel) {
        main.post(() -> {
            String info = "";
            if (panel != null) {
                heightEdit.setText(String.valueOf(panel.getHeight()));
                widthEdit.setText(String.valueOf(panel.getWidth()));
                info = " — " + panel.getWidth() + "×" + panel.getHeight();
            }
            applyDialect();
            Cap c = ble.cap();
            String proto = c == null ? "" : c.dialect();
            status.setText("Connected to " + name + info + " — protocol: " + proto);
            onLog("connected to " + name + info + ", protocol " + proto);
            setConnected(true);
        });
    }

    @Override public void onDisconnected(String why) {
        main.post(() -> { status.setText(why); setConnected(false); });
    }

    @Override public void onLog(String line) {
        String l = new SimpleDateFormat("HH:mm:ss.SSS ", Locale.US).format(new Date()) + line;
        main.post(() -> {
            logLines.add(l);
            while (logLines.size() > 300) logLines.remove(0);
            logView.setText(String.join("\n", logLines));
        });
    }

    private void applyDialect() {
        int i = protoSpin.getSelectedItemPosition();
        prefs.edit().putInt("proto", i).apply();
        Cap c = ble.cap();
        if (c != null) c.setDialect(i == 1 ? "iled" : i == 2 ? "coolledx" : "auto");
    }

    private void setConnected(boolean on) {
        for (View v : needsCap) enable(v, on);
        enable(connectBtn, !on);
        enable(disconnectBtn, on);
    }

    private static void enable(View v, boolean on) {
        v.setEnabled(on);
        v.setAlpha(on ? 1f : 0.4f);
    }

    private interface CapCall { void call(Cap c) throws Exception; }

    private void run(CapCall fn) {
        Cap c = ble.cap();
        if (c == null) return;
        worker.execute(() -> {
            try { fn.call(c); } catch (Exception e) { onLog("error: " + e.getMessage()); }
        });
    }

    // ------------------------------------------------------------------ message

    private void readPanel() {
        try {
            int h = Integer.parseInt(heightEdit.getText().toString().trim());
            int w = Integer.parseInt(widthEdit.getText().toString().trim());
            if (h >= 8 && h % 8 == 0 && h <= 64 && w >= 8 && w <= 1024) {
                panelH = h; panelW = w;
                prefs.edit().putInt("height", h).putInt("width", w).apply();
            }
        } catch (NumberFormatException ignored) { }
    }

    private Image renderText() throws Exception {
        return TextRenderer.render(text.getText().toString(), colorSpin.getSelectedItemPosition(), !thin.isChecked(), panelH, panelW);
    }

    private void refreshPreview() {
        if (preview == null || colorSpin == null || thin == null) return;
        try {
            setLeds(preview, renderText().previewPNG());
        } catch (Exception e) {
            msg.setText(e.getMessage());
        }
    }

    private void sendText() {
        Cap c = ble.cap();
        String t = text.getText().toString();
        if (c == null || t.trim().isEmpty()) return;
        final Image img;
        try { img = renderText(); } catch (Exception e) { msg.setText(e.getMessage()); return; }
        int effect = effectSpin.getSelectedItemPosition();
        prefs.edit().putString("lastText", t).putInt("color", colorSpin.getSelectedItemPosition()).putInt("effect", effect).apply();
        int len = t.codePointCount(0, t.length());
        String mode = EFFECT_KEYS[effect];
        int sp = speed.getProgress(), w = panelW;
        upload(sendBtn, "Sending…", "Sent ✓", p -> c.sendText(img, len, mode, w, sp, p));
    }

    private interface Upload { void go(com.jamalxcode.ledcap.core.ledcap.Progress p) throws Exception; }

    private void upload(Button btn, String busy, String done, Upload u) {
        enable(btn, false);
        progress.setProgress(0);
        progress.setVisibility(View.VISIBLE);
        msg.setText(busy);
        worker.execute(() -> {
            String result;
            try {
                u.go((i, n) -> main.post(() -> progress.setProgress((int) (100 * i / Math.max(n, 1)))));
                result = done;
            } catch (Exception e) {
                onLog("send failed: " + e.getMessage());
                result = "Failed: " + e.getMessage() + " (see the Bluetooth log under Advanced)";
            }
            String r = result;
            main.post(() -> {
                msg.setText(r);
                progress.setVisibility(View.GONE);
                enable(btn, ble.connected());
            });
        });
    }

    private void saveMessage() {
        String t = text.getText().toString().trim();
        if (t.isEmpty()) return;
        List<String> l = saved();
        l.remove(t);
        l.add(0, t);
        while (l.size() > 50) l.remove(l.size() - 1);
        prefs.edit().putString("saved", new JSONArray(l).toString()).apply();
        drawSaved();
    }

    private List<String> saved() {
        List<String> l = new ArrayList<>();
        try {
            JSONArray a = new JSONArray(prefs.getString("saved", "[]"));
            for (int i = 0; i < a.length(); i++) l.add(a.getString(i));
        } catch (Exception ignored) { }
        return l;
    }

    private void drawSaved() {
        savedBox.removeAllViews();
        for (String s : saved()) {
            TextView t = label(s, 16);
            t.setPadding(dp(4), dp(10), dp(4), dp(10));
            t.setOnClickListener(v -> text.setText(s));
            t.setOnLongClickListener(v -> {
                List<String> l = saved();
                l.remove(s);
                prefs.edit().putString("saved", new JSONArray(l).toString()).apply();
                drawSaved();
                return true;
            });
            savedBox.addView(t);
        }
    }

    // ------------------------------------------------------------------ birthday party

    private GridLayout grid() {
        GridLayout g = new GridLayout(this);
        g.setColumnCount(2);
        return g;
    }

    private TextView sectionLabel(String t) {
        TextView v = label(t, 14);
        v.setTypeface(Typeface.DEFAULT_BOLD);
        v.setPadding(0, dp(10), 0, dp(4));
        return v;
    }

    private void showParty(int i) {
        String name = partyName.getText().toString(), age = partyAge.getText().toString();
        prefs.edit().putString("partyName", name).putString("partyAge", age).apply();
        String title = Ledcap.partyTitle(i);
        final Show show;
        try {
            show = Ledcap.buildParty(Ledcap.partyID(i), name, age, panelH, panelW);
        } catch (Exception e) {
            partyInfo.setText(e.getMessage());
            return;
        }
        partyShow = show;
        int n = (int) show.previewFrames();
        partyFrames = new Bitmap[n];
        for (int k = 0; k < n; k++) {
            byte[] png = show.previewPNG(k);
            partyFrames[k] = BitmapFactory.decodeByteArray(png, 0, png.length);
        }
        animateParty(++partyGen, 0);

        Cap c = ble.cap();
        if (c == null) {
            partyInfo.setText(title + ": preview only. Connect the cap to show it.");
            return;
        }
        if (partyBusy) {
            partyInfo.setText("Still sending the last one…");
            return;
        }
        partyBusy = true;
        partyInfo.setText("Sending " + title + "…");
        progress.setProgress(0);
        progress.setVisibility(View.VISIBLE);
        int sp = speed.getProgress();
        worker.execute(() -> {
            String result;
            try {
                c.sendShow(show, sp, (d, t) -> main.post(() -> progress.setProgress((int) (100 * d / Math.max(t, 1)))));
                result = title + " is on the cap ✓";
            } catch (Exception e) {
                onLog(title + " failed: " + e.getMessage());
                result = title + " failed: " + e.getMessage();
            }
            partyBusy = false;
            String r = result;
            main.post(() -> {
                partyInfo.setText(r);
                progress.setVisibility(View.GONE);
            });
        });
    }

    private void animateParty(int gen, int i) {
        if (gen != partyGen || partyFrames == null || partyFrames.length == 0) return;
        showBitmap(partyPreview, partyFrames[i]);
        if (partyFrames.length > 1) {
            main.postDelayed(() -> animateParty(gen, (i + 1) % partyFrames.length), Math.max(partyShow.previewDelay(i), 20));
        }
    }

    // ------------------------------------------------------------------ picture

    private void choosePicture() {
        Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT);
        i.addCategory(Intent.CATEGORY_OPENABLE);
        i.setType("image/*");
        startActivityForResult(i, REQ_PICTURE);
    }

    @Override protected void onActivityResult(int req, int res, Intent data) {
        super.onActivityResult(req, res, data);
        if (req == REQ_PICTURE && res == RESULT_OK && data != null && data.getData() != null) {
            loadPicture(data.getData());
        }
    }

    private void handleShare(Intent i) {
        if (i != null && Intent.ACTION_SEND.equals(i.getAction()) && i.getType() != null && i.getType().startsWith("image/")) {
            @SuppressWarnings("deprecation")
            Uri u = android.os.Build.VERSION.SDK_INT >= 33
                    ? i.getParcelableExtra(Intent.EXTRA_STREAM, Uri.class)
                    : (Uri) i.getParcelableExtra(Intent.EXTRA_STREAM);
            if (u != null) loadPicture(u);
        }
    }

    private void loadPicture(Uri uri) {
        try (InputStream in = getContentResolver().openInputStream(uri)) {
            ByteArrayOutputStream out = new ByteArrayOutputStream();
            byte[] buf = new byte[65536];
            for (int n; in != null && (n = in.read(buf)) > 0; ) out.write(buf, 0, n);
            picBytes = out.toByteArray();
            renderPicture();
        } catch (Exception e) {
            picInfo.setText("Couldn't open the picture: " + e.getMessage());
        }
    }

    private void renderPicture() {
        if (picBytes == null || picInfo == null) return;
        int fit = fitSpin.getSelectedItemPosition();
        prefs.edit().putInt("fit", fit).apply();
        try {
            try {
                picture = Ledcap.loadPicture(picBytes, panelH, panelW, fit);
            } catch (Exception notPngJpegGif) {
                // HEIC, WebP…: let Android decode it, then pass it on as PNG
                Bitmap bm = BitmapFactory.decodeByteArray(picBytes, 0, picBytes.length);
                if (bm == null) throw notPngJpegGif;
                ByteArrayOutputStream png = new ByteArrayOutputStream();
                bm.compress(Bitmap.CompressFormat.PNG, 100, png);
                picture = Ledcap.loadPicture(png.toByteArray(), panelH, panelW, fit);
            }
        } catch (Exception e) {
            picInfo.setText("Couldn't use the picture: " + e.getMessage());
            return;
        }
        int n = (int) picture.frames();
        picFrames = new Bitmap[n];
        for (int i = 0; i < n; i++) {
            byte[] png = picture.previewPNG(i);
            picFrames[i] = BitmapFactory.decodeByteArray(png, 0, png.length);
        }
        String info = picture.width() + "×" + panelH;
        if (n > 1) info += ", " + n + " frames (animation)";
        else if (picture.width() > panelW) {
            info += ", wider than the screen: pick a scroll effect";
            if (picEffectSpin.getSelectedItemPosition() == 4) picEffectSpin.setSelection(0);
        }
        picInfo.setText(info);
        int gen = ++picGen;
        animate(gen, 0);
    }

    private void animate(int gen, int i) {
        if (gen != picGen || picFrames == null) return;
        showBitmap(picPreview, picFrames[i]);
        if (picFrames.length > 1) {
            main.postDelayed(() -> animate(gen, (i + 1) % picFrames.length), Math.max(picture.delay(i), 20));
        }
    }

    private void sendPicture() {
        Cap c = ble.cap();
        if (c == null) return;
        if (picture == null) { picInfo.setText("Choose a picture first."); return; }
        Picture p = picture;
        String mode = EFFECT_KEYS[picEffectSpin.getSelectedItemPosition()];
        int sp = speed.getProgress();
        upload(sendPicBtn, "Sending picture…", "Picture sent ✓", pr -> c.sendPicture(p, mode, sp, pr));
    }

    // ------------------------------------------------------------------ small UI helpers

    private int dp(int v) { return (int) TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, v, getResources().getDisplayMetrics()); }

    private LinearLayout vbox() {
        LinearLayout l = new LinearLayout(this);
        l.setOrientation(LinearLayout.VERTICAL);
        return l;
    }

    private LinearLayout row(View... views) {
        LinearLayout l = new LinearLayout(this);
        l.setOrientation(LinearLayout.HORIZONTAL);
        l.setGravity(Gravity.CENTER_VERTICAL);
        for (View v : views) {
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                    v instanceof SeekBar ? 0 : ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT,
                    v instanceof SeekBar ? 1 : 0);
            lp.setMarginEnd(dp(8));
            l.addView(v, lp);
        }
        return l;
    }

    private LinearLayout card(LinearLayout root, String title) {
        LinearLayout c = vbox();
        c.setPadding(dp(14), dp(12), dp(14), dp(14));
        GradientDrawable bg = new GradientDrawable();
        bg.setColor(0x14FFFFFF);
        bg.setCornerRadius(dp(14));
        c.setBackground(bg);
        TextView t = label(title.toUpperCase(Locale.ROOT), 13);
        t.setTypeface(Typeface.DEFAULT_BOLD);
        t.setAlpha(0.7f);
        c.addView(t);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = dp(12);
        root.addView(c, lp);
        return c;
    }

    private TextView label(String s, int sp) {
        TextView t = new TextView(this);
        t.setText(s);
        t.setTextSize(sp);
        return t;
    }

    private TextView small(String s) {
        TextView t = label(s, 13);
        t.setAlpha(0.75f);
        return t;
    }

    private Button button(String s, boolean primary, View.OnClickListener l) {
        Button b = new Button(this);
        b.setText(s);
        b.setAllCaps(false);
        if (primary) {
            b.setBackgroundTintList(android.content.res.ColorStateList.valueOf(ACCENT));
            b.setTextColor(0xFF04111F);
        }
        b.setOnClickListener(l);
        return b;
    }

    private Spinner spinner(String[] items, int sel, Runnable onChange) {
        Spinner s = new Spinner(this);
        s.setAdapter(new ArrayAdapter<>(this, android.R.layout.simple_spinner_dropdown_item, items));
        s.setSelection(Math.min(Math.max(sel, 0), items.length - 1), false);
        if (onChange != null) {
            s.setOnItemSelectedListener(new AdapterView.OnItemSelectedListener() {
                public void onItemSelected(AdapterView<?> p, View v, int pos, long id) { onChange.run(); }
                public void onNothingSelected(AdapterView<?> p) { }
            });
        }
        return s;
    }

    private SeekBar seek(int v) {
        SeekBar s = new SeekBar(this);
        s.setMax(255);
        s.setProgress(v);
        return s;
    }

    private interface IntFn { void apply(int v); }

    private SeekBar.OnSeekBarChangeListener onStop(IntFn fn) {
        return new SeekBar.OnSeekBarChangeListener() {
            public void onProgressChanged(SeekBar s, int p, boolean u) { }
            public void onStartTrackingTouch(SeekBar s) { }
            public void onStopTrackingTouch(SeekBar s) { fn.apply(s.getProgress()); }
        };
    }

    private EditText numberEdit(int v) {
        EditText e = new EditText(this);
        e.setInputType(android.text.InputType.TYPE_CLASS_NUMBER);
        e.setText(String.valueOf(v));
        e.setMinEms(3);
        return e;
    }

    private ImageView ledView() {
        ImageView v = new ImageView(this);
        v.setBackgroundColor(Color.BLACK);
        v.setAdjustViewBounds(true);
        v.setScaleType(ImageView.ScaleType.FIT_START);
        return v;
    }

    private HorizontalScrollView hscroll(View v) {
        HorizontalScrollView h = new HorizontalScrollView(this);
        h.setBackgroundColor(Color.BLACK);
        h.setPadding(dp(6), dp(6), dp(6), dp(6));
        h.addView(v);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = dp(8);
        lp.bottomMargin = dp(8);
        h.setLayoutParams(lp);
        return h;
    }

    private void setLeds(ImageView v, byte[] png) {
        showBitmap(v, BitmapFactory.decodeByteArray(png, 0, png.length));
    }

    /** LED previews are 8 px per LED; show each LED about 9 dp so 32 LEDs fit a phone. */
    private void showBitmap(ImageView v, Bitmap bm) {
        if (bm == null) return;
        int leds = bm.getWidth() / 8, rows = bm.getHeight() / 8;
        v.setImageBitmap(bm);
        v.setLayoutParams(new HorizontalScrollView.LayoutParams(leds * dp(9), rows * dp(9)));
        v.setScaleType(ImageView.ScaleType.FIT_XY);
    }

    private void copyLog() {
        ClipboardManager cm = getSystemService(ClipboardManager.class);
        cm.setPrimaryClip(ClipData.newPlainText("LED Cap log", String.join("\n", logLines)));
        msg.setText("Log copied");
    }
}
