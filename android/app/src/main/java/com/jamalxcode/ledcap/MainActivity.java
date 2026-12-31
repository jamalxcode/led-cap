package com.jamalxcode.ledcap;

import android.Manifest;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Typeface;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.net.Uri;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.text.Editable;
import android.text.TextWatcher;
import android.util.TypedValue;
import android.view.LayoutInflater;
import android.view.MenuItem;
import android.view.View;
import android.view.inputmethod.EditorInfo;
import android.widget.GridLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

import androidx.appcompat.app.AppCompatActivity;
import androidx.core.graphics.Insets;
import androidx.core.view.ViewCompat;
import androidx.core.view.WindowCompat;
import androidx.core.view.WindowInsetsCompat;

import com.google.android.material.appbar.AppBarLayout;
import com.google.android.material.appbar.MaterialToolbar;
import com.google.android.material.bottomnavigation.BottomNavigationView;
import com.google.android.material.button.MaterialButton;
import com.google.android.material.button.MaterialButtonToggleGroup;
import com.google.android.material.chip.Chip;
import com.google.android.material.chip.ChipGroup;
import com.google.android.material.color.DynamicColors;
import com.google.android.material.dialog.MaterialAlertDialogBuilder;
import com.google.android.material.floatingactionbutton.ExtendedFloatingActionButton;
import com.google.android.material.materialswitch.MaterialSwitch;
import com.google.android.material.progressindicator.LinearProgressIndicator;
import com.google.android.material.slider.Slider;
import com.google.android.material.snackbar.Snackbar;
import com.google.android.material.textfield.MaterialAutoCompleteTextView;
import com.google.android.material.textfield.TextInputEditText;
import com.google.android.material.textfield.TextInputLayout;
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

/**
 * The app's one screen, laid out the Material 3 way: a top app bar (connect,
 * overflow menu), bottom navigation between Message, Party, Picture and
 * Settings, and a floating action button for the page's main action.
 */
public class MainActivity extends AppCompatActivity implements BleCap.Listener {
    private static final int REQ_PERMS = 1, REQ_PICTURE = 2;
    private static final String[] EFFECTS = {"Scroll left", "Scroll right", "Scroll up", "Scroll down", "Static", "Snowflake", "Picture", "Laser"};
    private static final String[] EFFECT_KEYS = {"left", "right", "up", "down", "static", "snow", "picture", "laser"};
    private static final String[] FITS = {"Fit whole picture", "Fill screen (crop)", "Fit height (for scrolling)"};
    private static final String[] PROTOCOLS = {"Automatic (from the cap's name)", "iLed (iLedHat…)", "CoolLEDX"};
    private static final int[] SWATCHES = {0xFFFFFFFF, 0xFFFF3B30, 0xFF34C759, 0xFF0A84FF, 0xFFFFD60A, 0xFF64D2FF, 0xFFFF2D9B, 0};
    private static final int PAGE_TEXT = 0, PAGE_PARTY = 1, PAGE_PICTURE = 2, PAGE_SETTINGS = 3;
    private static final int[] NAV_IDS = {R.id.nav_text, R.id.nav_party, R.id.nav_picture, R.id.nav_settings};

    private final Handler main = new Handler(Looper.getMainLooper());
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private SharedPreferences prefs;
    private BleCap ble;
    private Updater updater;

    private MaterialToolbar toolbar;
    private LinearProgressIndicator progress;
    private ExtendedFloatingActionButton fab;
    private BottomNavigationView nav;
    private View[] pages;
    private int page;
    private boolean connected, busy;

    private TextInputLayout textLayout;
    private TextInputEditText text, heightEdit, widthEdit, partyName, partyAge;
    private MaterialAutoCompleteTextView picEffectMenu;
    private int colorIdx, effectIdx, fitIdx, picEffectIdx = 4, protoIdx;
    private MaterialSwitch thin;
    private ImageView preview, picPreview, partyPreview;
    private Slider bright, speed;
    private LinearLayout savedBox;
    private TextView savedEmpty, picInfo, partyInfo;
    private final List<View> needsCap = new ArrayList<>();
    private final List<String> logLines = new ArrayList<>();

    private Picture picture;
    private Bitmap[] picFrames;
    private int picGen;
    private byte[] picBytes;
    private int panelH = 16, panelW = 32;
    private Bitmap[] partyFrames;
    private Show partyShow;
    private int partyGen, occasion;
    private volatile boolean partyBusy;

    // ------------------------------------------------------------------ layout

    @Override protected void onCreate(Bundle b) {
        DynamicColors.applyToActivityIfAvailable(this); // Material You colours from the wallpaper
        super.onCreate(b);
        WindowCompat.setDecorFitsSystemWindows(getWindow(), false); // edge to edge
        setContentView(R.layout.activity_main);
        prefs = getSharedPreferences("ledcap", MODE_PRIVATE);
        ble = new BleCap(this, this);
        updater = new Updater(this);
        panelH = prefs.getInt("height", 16);
        panelW = prefs.getInt("width", 32);

        toolbar = findViewById(R.id.toolbar);
        toolbar.setOnMenuItemClickListener(this::onMenu);
        progress = findViewById(R.id.progress);
        fab = findViewById(R.id.fab);
        nav = findViewById(R.id.nav);
        pages = new View[]{findViewById(R.id.page_text), findViewById(R.id.page_party), findViewById(R.id.page_picture), findViewById(R.id.page_settings)};
        applyInsets();

        buildTextPage();
        buildPartyPage();
        buildPicturePage();
        buildSettingsPage();

        nav.setOnItemSelectedListener(item -> {
            int id = item.getItemId();
            for (int i = 0; i < NAV_IDS.length; i++) if (NAV_IDS[i] == id) showPage(i);
            return true;
        });
        fab.setOnClickListener(v -> onFab());
        int start = Math.min(Math.max(prefs.getInt("page", PAGE_TEXT), 0), 3);
        nav.setSelectedItemId(NAV_IDS[start]);
        showPage(start);

        setConnected(false);
        refreshPreview();
        handleShare(getIntent());
    }

    /** Edge to edge: the app bar takes the status bar, the bottom bar the navigation bar, the keyboard pushes the content up. */
    private void applyInsets() {
        AppBarLayout appbar = findViewById(R.id.appbar);
        ViewCompat.setOnApplyWindowInsetsListener(findViewById(R.id.root), (v, wi) -> {
            Insets bars = wi.getInsets(WindowInsetsCompat.Type.systemBars() | WindowInsetsCompat.Type.displayCutout());
            Insets ime = wi.getInsets(WindowInsetsCompat.Type.ime());
            boolean typing = ime.bottom > bars.bottom;
            appbar.setPadding(bars.left, bars.top, bars.right, 0);
            nav.setVisibility(typing ? View.GONE : View.VISIBLE);
            v.setPadding(0, 0, 0, typing ? ime.bottom : 0);
            return wi;
        });
    }

    private void showPage(int p) {
        page = p;
        prefs.edit().putInt("page", p).apply();
        for (int i = 0; i < pages.length; i++) pages[i].setVisibility(i == p ? View.VISIBLE : View.GONE);
        updateFab();
    }

    /** The floating button is the page's main action: Connect first, then Send. */
    private void updateFab() {
        if (page == PAGE_SETTINGS) { fab.hide(); return; }
        fab.show();
        if (page == PAGE_PARTY) {
            fab.setText("Surprise me");
            fab.setIconResource(R.drawable.ic_dice);
        } else if (!connected) {
            fab.setText("Connect");
            fab.setIconResource(R.drawable.ic_bluetooth);
        } else {
            fab.setText(page == PAGE_PICTURE ? "Send picture" : "Send");
            fab.setIconResource(R.drawable.ic_send);
        }
        fab.setEnabled(!busy || page == PAGE_PARTY);
    }

    private void onFab() {
        if (page == PAGE_PARTY) { surprise(); return; }
        if (!connected) { connect(); return; }
        if (page == PAGE_PICTURE) sendPicture(); else sendText();
    }

    private boolean onMenu(MenuItem item) {
        int id = item.getItemId();
        if (id == R.id.action_connect) {
            if (connected) disconnect(); else connect();
        } else if (id == R.id.action_updates) {
            updater.check();
        } else if (id == R.id.action_log) {
            showLog();
        } else if (id == R.id.action_about) {
            new MaterialAlertDialogBuilder(this)
                    .setTitle("LED Cap " + Updater.currentVersion(this))
                    .setMessage("Controls your LED cap over Bluetooth. Your text and pictures go only to the cap.\n\ngithub.com/jamalxcode/led-cap")
                    .setPositiveButton("OK", null)
                    .show();
        }
        return true;
    }

    private void buildTextPage() {
        preview = findViewById(R.id.preview);
        textLayout = findViewById(R.id.text_layout);
        text = findViewById(R.id.text);
        text.setText(prefs.getString("lastText", "HELLO"));
        text.setOnEditorActionListener((v, id, e) -> {
            if (id == EditorInfo.IME_ACTION_SEND) { if (connected) sendText(); else connect(); return true; }
            return false;
        });
        text.addTextChangedListener(watcher(this::refreshPreview));

        ChipGroup colors = findViewById(R.id.colors);
        colorIdx = prefs.getInt("color", 0);
        for (int i = 0; i < TextRenderer.COLOR_NAMES.length; i++) {
            Chip c = new Chip(this);
            c.setText(capitalize(TextRenderer.COLOR_NAMES[i]));
            c.setCheckable(true);
            c.setCheckedIconVisible(true);
            c.setChipIcon(swatch(i));
            c.setChipIconVisible(true);
            c.setId(View.generateViewId());
            int k = i;
            c.setOnCheckedChangeListener((v, on) -> { if (on) { colorIdx = k; refreshPreview(); } });
            colors.addView(c);
            if (i == colorIdx) c.setChecked(true);
        }

        effectIdx = prefs.getInt("effect", 0);
        dropdown(findViewById(R.id.effect), EFFECTS, effectIdx, i -> effectIdx = i);
        thin = findViewById(R.id.thin);
        thin.setOnCheckedChangeListener((v, c) -> refreshPreview());

        savedBox = findViewById(R.id.saved);
        savedEmpty = findViewById(R.id.saved_empty);
        findViewById(R.id.save).setOnClickListener(v -> saveMessage());
        drawSaved();
    }

    private void buildPartyPage() {
        partyPreview = findViewById(R.id.party_preview);
        partyInfo = findViewById(R.id.party_info);
        partyName = findViewById(R.id.party_name);
        partyAge = findViewById(R.id.party_age);
        partyName.setText(prefs.getString("partyName", ""));
        partyAge.setText(prefs.getString("partyAge", ""));
        occasion = Math.min(Math.max(prefs.getInt("partyOccasion", 0), 0), (int) Ledcap.partyOccasions() - 1);
        MaterialButtonToggleGroup pick = findViewById(R.id.party_occasion);
        for (int i = 0; i < Ledcap.partyOccasions(); i++) {
            MaterialButton b = new MaterialButton(this, null, com.google.android.material.R.attr.materialButtonOutlinedStyle);
            b.setId(View.generateViewId());
            b.setText(Ledcap.partyOccasionName(i));
            b.setTag(i);
            pick.addView(b, new LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1));
            if (i == occasion) pick.check(b.getId());
        }
        pick.addOnButtonCheckedListener((g, id, on) -> {
            if (!on) return;
            occasion = (int) g.findViewById(id).getTag();
            prefs.edit().putInt("partyOccasion", occasion).apply();
            fillParty();
        });
        fillParty();
    }

    /** The buttons for the chosen occasion. */
    private void fillParty() {
        GridLayout anims = findViewById(R.id.party_anims), banners = findViewById(R.id.party_banners);
        anims.removeAllViews();
        banners.removeAllViews();
        LayoutInflater inf = getLayoutInflater();
        for (int i = 0; i < Ledcap.partyCount(); i++) {
            if (Ledcap.partyOccasion(i) != occasion) continue;
            GridLayout g = Ledcap.partyIsBanner(i) ? banners : anims;
            MaterialButton pb = (MaterialButton) inf.inflate(R.layout.party_button, g, false);
            pb.setText(Ledcap.partyIcon(i) + "  " + Ledcap.partyTitle(i));
            int k = i;
            pb.setOnClickListener(v -> showParty(k));
            GridLayout.LayoutParams lp = new GridLayout.LayoutParams(GridLayout.spec(GridLayout.UNDEFINED), GridLayout.spec(GridLayout.UNDEFINED, 1f));
            lp.width = 0;
            lp.setMargins(dp(4), dp(2), dp(4), dp(2));
            g.addView(pb, lp);
        }
    }

    private void buildPicturePage() {
        picPreview = findViewById(R.id.pic_preview);
        picInfo = findViewById(R.id.pic_info);
        findViewById(R.id.choose).setOnClickListener(v -> choosePicture());
        fitIdx = prefs.getInt("fit", 0);
        dropdown(findViewById(R.id.fit), FITS, fitIdx, i -> { fitIdx = i; renderPicture(); });
        picEffectMenu = findViewById(R.id.pic_effect);
        dropdown(picEffectMenu, EFFECTS, picEffectIdx, i -> picEffectIdx = i);
    }

    private void buildSettingsPage() {
        bright = findViewById(R.id.bright);
        speed = findViewById(R.id.speed);
        bright.setValue(clamp(prefs.getInt("bright", 128), 1, 255));
        speed.setValue(clamp(prefs.getInt("speed", 128), 0, 255));
        bright.addOnSliderTouchListener(onRelease(v -> { prefs.edit().putInt("bright", v).apply(); run(c -> c.brightness(v)); }));
        speed.addOnSliderTouchListener(onRelease(v -> { prefs.edit().putInt("speed", v).apply(); run(c -> c.speed(v)); }));
        View on = findViewById(R.id.screen_on), off = findViewById(R.id.screen_off);
        on.setOnClickListener(v -> run(c -> c.power(true)));
        off.setOnClickListener(v -> run(c -> c.power(false)));
        needsCap.add(bright); needsCap.add(speed); needsCap.add(on); needsCap.add(off);

        heightEdit = findViewById(R.id.panel_h);
        widthEdit = findViewById(R.id.panel_w);
        heightEdit.setText(String.valueOf(panelH));
        widthEdit.setText(String.valueOf(panelW));
        TextWatcher sizeWatch = watcher(() -> { readPanel(); refreshPreview(); renderPicture(); });
        heightEdit.addTextChangedListener(sizeWatch);
        widthEdit.addTextChangedListener(sizeWatch);
        protoIdx = prefs.getInt("proto", 0);
        dropdown(findViewById(R.id.proto), PROTOCOLS, protoIdx, i -> { protoIdx = i; applyDialect(); });

        this.<TextView>findViewById(R.id.version).setText("LED Cap " + Updater.currentVersion(this));
        findViewById(R.id.updates).setOnClickListener(v -> updater.check());
        findViewById(R.id.show_log).setOnClickListener(v -> showLog());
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
        busy = true;
        updateFab();
        progress.setIndeterminate(true);
        progress.setVisibility(View.VISIBLE);
        toolbar.setSubtitle("Searching for the cap…");
        ble.connect();
    }

    private void disconnect() {
        ble.disconnect();
        setConnected(false);
        toolbar.setSubtitle("Disconnected");
    }

    @Override public void onRequestPermissionsResult(int code, String[] perms, int[] res) {
        super.onRequestPermissionsResult(code, perms, res);
        if (code != REQ_PERMS) return;
        for (int r : res) {
            if (r != PackageManager.PERMISSION_GRANTED) {
                message("LED Cap needs the Nearby devices permission to talk to the cap.");
                return;
            }
        }
        connect();
    }

    @Override public void onStatus(String t) { main.post(() -> toolbar.setSubtitle(t)); }

    @Override public void onConnected(String name, Panel panel) {
        main.post(() -> {
            String info = "";
            if (panel != null) {
                heightEdit.setText(String.valueOf(panel.getHeight()));
                widthEdit.setText(String.valueOf(panel.getWidth()));
                info = " · " + panel.getWidth() + "×" + panel.getHeight();
            }
            applyDialect();
            Cap c = ble.cap();
            String proto = c == null ? "" : c.dialect();
            toolbar.setSubtitle("Connected to " + name + info);
            onLog("connected to " + name + info + ", protocol " + proto);
            setConnected(true);
        });
    }

    @Override public void onDisconnected(String why) {
        main.post(() -> { toolbar.setSubtitle(why); setConnected(false); });
    }

    @Override public void onLog(String line) {
        String l = new SimpleDateFormat("HH:mm:ss.SSS ", Locale.US).format(new Date()) + line;
        main.post(() -> {
            logLines.add(l);
            while (logLines.size() > 300) logLines.remove(0);
        });
    }

    private void applyDialect() {
        prefs.edit().putInt("proto", protoIdx).apply();
        Cap c = ble.cap();
        if (c != null) c.setDialect(protoIdx == 1 ? "iled" : protoIdx == 2 ? "coolledx" : "auto");
    }

    private void setConnected(boolean on) {
        connected = on;
        busy = false;
        progress.setVisibility(View.INVISIBLE);
        for (View v : needsCap) v.setEnabled(on);
        MenuItem m = toolbar.getMenu().findItem(R.id.action_connect);
        m.setTitle(on ? "Disconnect" : "Connect");
        m.setIcon(on ? R.drawable.ic_close : R.drawable.ic_bluetooth);
        updateFab();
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
            int h = Integer.parseInt(String.valueOf(heightEdit.getText()).trim());
            int w = Integer.parseInt(String.valueOf(widthEdit.getText()).trim());
            if (h >= 8 && h % 8 == 0 && h <= 64 && w >= 8 && w <= 1024) {
                panelH = h; panelW = w;
                prefs.edit().putInt("height", h).putInt("width", w).apply();
            }
        } catch (NumberFormatException ignored) { }
    }

    private Image renderText() throws Exception {
        return TextRenderer.render(String.valueOf(text.getText()), colorIdx, !thin.isChecked(), panelH, panelW);
    }

    private void refreshPreview() {
        if (preview == null || thin == null) return;
        try {
            setLeds(preview, renderText().previewPNG());
            textLayout.setError(null);
        } catch (Exception e) {
            textLayout.setError(e.getMessage());
        }
    }

    private void sendText() {
        Cap c = ble.cap();
        String t = String.valueOf(text.getText());
        if (c == null || t.trim().isEmpty() || busy) return;
        final Image img;
        try { img = renderText(); } catch (Exception e) { message(e.getMessage()); return; }
        prefs.edit().putString("lastText", t).putInt("color", colorIdx).putInt("effect", effectIdx).apply();
        int len = t.codePointCount(0, t.length());
        String mode = EFFECT_KEYS[effectIdx];
        int sp = (int) speed.getValue(), w = panelW;
        upload("Sent to the cap", p -> c.sendText(img, len, mode, w, sp, p));
    }

    private interface Upload { void go(com.jamalxcode.ledcap.core.ledcap.Progress p) throws Exception; }

    private void upload(String done, Upload u) {
        busy = true;
        updateFab();
        progress.setIndeterminate(false);
        progress.setProgressCompat(0, false);
        progress.setVisibility(View.VISIBLE);
        worker.execute(() -> {
            String result;
            try {
                u.go((i, n) -> main.post(() -> progress.setProgressCompat((int) (100 * i / Math.max(n, 1)), true)));
                result = done;
            } catch (Exception e) {
                onLog("send failed: " + e.getMessage());
                result = "Failed: " + e.getMessage();
            }
            String r = result;
            main.post(() -> {
                busy = false;
                progress.setVisibility(View.INVISIBLE);
                updateFab();
                message(r);
            });
        });
    }

    private void saveMessage() {
        String t = String.valueOf(text.getText()).trim();
        if (t.isEmpty()) return;
        List<String> l = saved();
        l.remove(t);
        l.add(0, t);
        while (l.size() > 50) l.remove(l.size() - 1);
        prefs.edit().putString("saved", new JSONArray(l).toString()).apply();
        drawSaved();
        message("Saved");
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
        List<String> all = saved();
        ((View) savedBox.getParent()).setVisibility(all.isEmpty() ? View.GONE : View.VISIBLE);
        savedEmpty.setVisibility(all.isEmpty() ? View.VISIBLE : View.GONE);
        LayoutInflater inf = getLayoutInflater();
        for (String s : all) {
            View row = inf.inflate(R.layout.saved_item, savedBox, false);
            ((TextView) row.findViewById(R.id.saved_text)).setText(s);
            row.setOnClickListener(v -> text.setText(s));
            row.findViewById(R.id.saved_delete).setOnClickListener(v -> {
                List<String> l = saved();
                l.remove(s);
                prefs.edit().putString("saved", new JSONArray(l).toString()).apply();
                drawSaved();
                Snackbar.make(fab, "Deleted", Snackbar.LENGTH_LONG).setAnchorView(fab).setAction("Undo", u -> {
                    List<String> back = saved();
                    back.add(0, s);
                    prefs.edit().putString("saved", new JSONArray(back).toString()).apply();
                    drawSaved();
                }).show();
            });
            savedBox.addView(row);
        }
    }

    // ------------------------------------------------------------------ party shows

    private void surprise() {
        List<Integer> shows = new ArrayList<>();
        for (int i = 0; i < Ledcap.partyCount(); i++) if (Ledcap.partyOccasion(i) == occasion) shows.add(i);
        showParty(shows.get((int) (Math.random() * shows.size())));
    }

    private void showParty(int i) {
        String name = String.valueOf(partyName.getText()), age = String.valueOf(partyAge.getText());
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
        progress.setIndeterminate(false);
        progress.setProgressCompat(0, false);
        progress.setVisibility(View.VISIBLE);
        int sp = (int) speed.getValue();
        worker.execute(() -> {
            String result;
            try {
                c.sendShow(show, sp, (d, t) -> main.post(() -> progress.setProgressCompat((int) (100 * d / Math.max(t, 1)), true)));
                result = title + " is on the cap ✓";
            } catch (Exception e) {
                onLog(title + " failed: " + e.getMessage());
                result = title + " failed: " + e.getMessage();
            }
            partyBusy = false;
            String r = result;
            main.post(() -> {
                partyInfo.setText(r);
                progress.setVisibility(View.INVISIBLE);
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

    @SuppressWarnings("deprecation")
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
            Uri u = i.getParcelableExtra(Intent.EXTRA_STREAM, Uri.class);
            if (u != null) {
                nav.setSelectedItemId(R.id.nav_picture);
                loadPicture(u);
            }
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
        prefs.edit().putInt("fit", fitIdx).apply();
        try {
            try {
                picture = Ledcap.loadPicture(picBytes, panelH, panelW, fitIdx);
            } catch (Exception notPngJpegGif) {
                // HEIC, WebP…: let Android decode it, then pass it on as PNG
                Bitmap bm = BitmapFactory.decodeByteArray(picBytes, 0, picBytes.length);
                if (bm == null) throw notPngJpegGif;
                ByteArrayOutputStream png = new ByteArrayOutputStream();
                bm.compress(Bitmap.CompressFormat.PNG, 100, png);
                picture = Ledcap.loadPicture(png.toByteArray(), panelH, panelW, fitIdx);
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
            if (picEffectIdx == 4) { picEffectIdx = 0; picEffectMenu.setText(EFFECTS[0], false); }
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
        if (c == null || busy) return;
        if (picture == null) { message("Choose a picture first."); return; }
        Picture p = picture;
        String mode = EFFECT_KEYS[picEffectIdx];
        int sp = (int) speed.getValue();
        upload("Picture sent", pr -> c.sendPicture(p, mode, sp, pr));
    }

    // ------------------------------------------------------------------ log

    private void showLog() {
        TextView t = new TextView(this);
        t.setTypeface(Typeface.MONOSPACE);
        t.setTextSize(11);
        t.setTextIsSelectable(true);
        t.setText(logLines.isEmpty() ? "Nothing yet. Connect the cap to see what's sent and received." : String.join("\n", logLines));
        t.setPadding(dp(24), dp(8), dp(24), 0);
        ScrollView s = new ScrollView(this);
        s.addView(t);
        new MaterialAlertDialogBuilder(this)
                .setTitle("Bluetooth log")
                .setView(s)
                .setPositiveButton("Close", null)
                .setNeutralButton("Copy", (d, w) -> {
                    getSystemService(ClipboardManager.class).setPrimaryClip(ClipData.newPlainText("LED Cap log", String.join("\n", logLines)));
                    message("Log copied");
                })
                .show();
    }

    // ------------------------------------------------------------------ small helpers

    private void message(String m) {
        Snackbar s = Snackbar.make(fab, m, Snackbar.LENGTH_LONG);
        if (fab.isShown()) s.setAnchorView(fab);
        s.show();
    }

    private interface IntFn { void apply(int v); }

    /** An exposed dropdown menu (Material's replacement for a spinner). */
    private void dropdown(MaterialAutoCompleteTextView v, String[] items, int sel, IntFn onPick) {
        v.setSimpleItems(items);
        v.setText(items[Math.min(Math.max(sel, 0), items.length - 1)], false);
        v.setOnItemClickListener((p, view, pos, id) -> onPick.apply(pos));
    }

    private Slider.OnSliderTouchListener onRelease(IntFn fn) {
        return new Slider.OnSliderTouchListener() {
            @Override public void onStartTrackingTouch(Slider s) { }
            @Override public void onStopTrackingTouch(Slider s) { fn.apply((int) s.getValue()); }
        };
    }

    private static TextWatcher watcher(Runnable r) {
        return new TextWatcher() {
            public void beforeTextChanged(CharSequence s, int a, int c, int d) { }
            public void onTextChanged(CharSequence s, int a, int c, int d) { }
            public void afterTextChanged(Editable s) { r.run(); }
        };
    }

    /** A round colour swatch for a colour chip; the last one is a rainbow. */
    private Drawable swatch(int i) {
        GradientDrawable d = SWATCHES[i] == 0
                ? new GradientDrawable(GradientDrawable.Orientation.LEFT_RIGHT, new int[]{0xFFFF3B30, 0xFFFFD60A, 0xFF34C759, 0xFF0A84FF, 0xFFAF52DE})
                : new GradientDrawable();
        d.setShape(GradientDrawable.OVAL);
        if (SWATCHES[i] != 0) d.setColor(SWATCHES[i]);
        d.setStroke(dp(1), 0x40808080);
        d.setSize(dp(18), dp(18));
        return d;
    }

    private static String capitalize(String s) { return s.isEmpty() ? s : Character.toUpperCase(s.charAt(0)) + s.substring(1); }

    private static float clamp(int v, int lo, int hi) { return Math.max(lo, Math.min(hi, v)); }

    private int dp(int v) { return (int) TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, v, getResources().getDisplayMetrics()); }

    private void setLeds(ImageView v, byte[] png) {
        showBitmap(v, BitmapFactory.decodeByteArray(png, 0, png.length));
    }

    /** LED previews are 8 px per LED; show each LED about 9 dp so 32 LEDs fit a phone. */
    private void showBitmap(ImageView v, Bitmap bm) {
        if (bm == null) return;
        int leds = bm.getWidth() / 8, rows = bm.getHeight() / 8;
        v.setImageBitmap(bm);
        v.setMinimumHeight(0);
        v.setLayoutParams(new android.widget.FrameLayout.LayoutParams(leds * dp(9), rows * dp(9)));
        v.setScaleType(ImageView.ScaleType.FIT_XY);
    }
}
