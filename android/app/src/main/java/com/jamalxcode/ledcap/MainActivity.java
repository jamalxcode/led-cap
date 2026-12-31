package com.jamalxcode.ledcap;

import android.Manifest;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.graphics.Typeface;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.text.Editable;
import android.text.TextWatcher;
import android.util.TypedValue;
import android.view.MenuItem;
import android.view.View;
import android.view.inputmethod.EditorInfo;
import android.widget.GridLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

import androidx.appcompat.app.AlertDialog;
import androidx.appcompat.app.AppCompatActivity;
import androidx.core.content.IntentCompat;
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
import com.jamalxcode.ledcap.core.ledcap.Image;
import com.jamalxcode.ledcap.core.ledcap.Ledcap;
import com.jamalxcode.ledcap.core.ledcap.Picture;
import com.jamalxcode.ledcap.core.ledcap.Show;


import java.util.ArrayList;
import java.util.List;
import java.util.Set;

/**
 * The app's one screen, laid out the Material 3 way: a top app bar (connect,
 * overflow menu), bottom navigation between Message, Party, Picture and
 * Settings, and a floating action button for the page's main action.
 */
public class MainActivity extends AppCompatActivity implements Hub.Ui {
    private static final int REQ_PERMS = 1, REQ_PICTURE = 2, REQ_NOTIFY = 3;
    private static final String[] EFFECTS = {"Scroll left", "Scroll right", "Scroll up", "Scroll down", "Static", "Snowflake", "Picture", "Laser"};
    private static final List<String> EFFECT_KEYS = List.of("left", "right", "up", "down", "static", "snow", "picture", "laser");
    private static final String[] FITS = {"Fit whole picture", "Fill screen (crop)", "Fit height (for scrolling)"};
    private static final String[] PROTOCOLS = {"Automatic (from the cap's name)", "iLed (iLedHat…)", "CoolLEDX"};
    private static final int PAGE_TEXT = 0, PAGE_PARTY = 1, PAGE_PICTURE = 2, PAGE_PLAYLIST = 3, PAGE_SETTINGS = 4;
    private static final int[] NAV_IDS = {R.id.nav_text, R.id.nav_party, R.id.nav_picture, R.id.nav_playlist, R.id.nav_settings};
    private static final int FAVOURITES = -1;

    private Hub hub;
    private SharedPreferences prefs;
    private Updater updater;

    private MaterialToolbar toolbar;
    private LinearProgressIndicator progress;
    private ExtendedFloatingActionButton fab;
    private BottomNavigationView nav;
    private View[] pages;
    private int page;
    private boolean drawing, choose;

    private TextInputLayout textLayout;
    private TextInputEditText text, heightEdit, widthEdit, partyName, partyAge, partySearch;
    private MaterialAutoCompleteTextView effectMenu, picEffectMenu;
    private String color = "white", effect = "left", picEffect = "static", effectsFor = "";
    private final List<String> words = new ArrayList<>(); // colour per word
    private int word = -1; // the word being coloured, -1 for all
    private ColorChips colors;
    private ChipGroup wordChips;
    private int fitIdx, protoIdx, occasion;
    private MaterialSwitch thin;
    private LedView preview, picPreview, partyPreview;
    private Slider bright, speed;
    private LinearLayout savedBox;
    private TextView savedEmpty, picInfo, partyInfo;
    private final List<View> needsCap = new ArrayList<>();
    private DrawPage draw;
    private PlaylistPage playlist;
    private AlertDialog chooser;
    private boolean filling; // the app, not the user, is writing in the panel size fields
    private final Runnable panelTyped = this::panelTyped, search = this::fillParty;

    // ------------------------------------------------------------------ layout

    @Override protected void onCreate(Bundle b) {
        DynamicColors.applyToActivityIfAvailable(this); // Material You colours from the wallpaper
        super.onCreate(b);
        WindowCompat.setDecorFitsSystemWindows(getWindow(), false); // edge to edge
        setContentView(R.layout.activity_main);
        hub = Hub.get(this);
        prefs = hub.prefs;
        updater = new Updater(this);

        toolbar = findViewById(R.id.toolbar);
        toolbar.setOnMenuItemClickListener(this::onMenu);
        progress = findViewById(R.id.progress);
        fab = findViewById(R.id.fab);
        nav = findViewById(R.id.nav);
        pages = new View[]{findViewById(R.id.page_text), findViewById(R.id.page_party), findViewById(R.id.page_picture), findViewById(R.id.page_playlist), findViewById(R.id.page_settings)};
        applyInsets();

        buildTextPage();
        buildPartyPage();
        buildPicturePage();
        buildSettingsPage();
        draw = new DrawPage(this, hub);
        playlist = new PlaylistPage(this, hub);

        nav.setOnItemSelectedListener(item -> {
            int id = item.getItemId();
            for (int i = 0; i < NAV_IDS.length; i++) if (NAV_IDS[i] == id) showPage(i);
            return true;
        });
        fab.setOnClickListener(v -> onFab());
        int start = Math.min(Math.max(prefs.getInt("page", PAGE_TEXT), 0), NAV_IDS.length - 1);
        nav.setSelectedItemId(NAV_IDS[start]);
        showPage(start);

        hub.attach(this);
        refresh();
        if (b == null) handleShare(getIntent());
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
        flushPanel();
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
        } else if (page == PAGE_PLAYLIST) {
            fab.setText(hub.stage.playing() ? "Stop" : "Play");
            fab.setIconResource(hub.stage.playing() ? R.drawable.ic_stop : R.drawable.ic_play);
        } else if (!hub.connected) {
            fab.setText(hub.connecting ? "Connecting…" : "Connect");
            fab.setIconResource(R.drawable.ic_bluetooth);
        } else {
            fab.setText(page != PAGE_PICTURE ? "Send" : drawing ? "Send drawing" : "Send picture");
            fab.setIconResource(R.drawable.ic_send);
        }
        fab.setEnabled(page == PAGE_PARTY || page == PAGE_PLAYLIST || !(hub.busy || hub.connecting));
    }

    private void onFab() {
        if (page == PAGE_PARTY) surprise();
        else if (page == PAGE_PLAYLIST) playlist.toggle();
        else if (!hub.connected) connect(false);
        else if (page != PAGE_PICTURE) sendText();
        else if (drawing) sendDrawing();
        else sendPicture();
    }

    private boolean onMenu(MenuItem item) {
        int id = item.getItemId();
        if (id == R.id.action_connect) {
            if (hub.connected || hub.connecting) hub.disconnect(); else connect(false);
        } else if (id == R.id.action_choose) {
            connect(true);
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
            if (id == EditorInfo.IME_ACTION_SEND) { if (hub.connected) sendText(); else connect(false); return true; }
            return false;
        });
        text.addTextChangedListener(watcher(() -> { drawWords(); refreshPreview(); }));

        // before 1.8 the colour was stored as a number
        int old = Math.min(Math.max(prefs.getInt("color", 0), 0), TextRenderer.COLOR_NAMES.length - 1);
        color = prefs.getString("colorName", TextRenderer.COLOR_NAMES[old]);
        words.addAll(hub.strings("wordColors"));
        colors = new ColorChips(this, findViewById(R.id.colors), true, c -> {
            if (word < 0) {
                color = c;
                words.clear();
            } else {
                while (words.size() <= word) words.add("");
                words.set(word, c);
            }
            refreshPreview();
        });
        colors.select(color);
        wordChips = findViewById(R.id.words);
        drawWords();

        effectMenu = findViewById(R.id.effect);
        effect = prefs.getString("effectKey", EFFECT_KEYS.get(Math.min(Math.max(prefs.getInt("effect", 0), 0), EFFECTS.length - 1)));
        thin = findViewById(R.id.thin);
        thin.setChecked(prefs.getBoolean("thin", false));
        thin.setOnCheckedChangeListener((v, c) -> refreshPreview());

        savedBox = findViewById(R.id.saved);
        savedEmpty = findViewById(R.id.saved_empty);
        findViewById(R.id.save).setOnClickListener(v -> saveMessage());
        drawSaved();
    }

    /** One chip per word, so each can have its own colour; hidden for a single word. */
    private void drawWords() {
        String[] all = String.valueOf(text.getText()).trim().split("\\s+");
        findViewById(R.id.words_scroll).setVisibility(all.length < 2 ? View.GONE : View.VISIBLE);
        if (word >= all.length || all.length < 2) {
            word = -1;
            colors.select(color);
        }
        wordChips.removeAllViews();
        for (int i = -1; i < all.length; i++) {
            Chip c = new Chip(this);
            c.setText(i < 0 ? "All words" : all[i]);
            c.setCheckable(true);
            c.setId(View.generateViewId());
            int k = i;
            c.setOnClickListener(v -> {
                word = k;
                c.setChecked(true);
                colors.select(k >= 0 && k < words.size() && !words.get(k).isEmpty() ? words.get(k) : color);
            });
            wordChips.addView(c);
            if (i == word) c.setChecked(true);
        }
    }

    private void buildPartyPage() {
        partyPreview = findViewById(R.id.party_preview);
        partyInfo = findViewById(R.id.party_info);
        partyName = findViewById(R.id.party_name);
        partyAge = findViewById(R.id.party_age);
        partySearch = findViewById(R.id.party_search);
        partyName.setText(prefs.getString("partyName", ""));
        partyAge.setText(prefs.getString("partyAge", ""));
        TextWatcher who = watcher(() -> prefs.edit().putString("partyName", String.valueOf(partyName.getText()))
                .putString("partyAge", String.valueOf(partyAge.getText())).apply());
        partyName.addTextChangedListener(who);
        partyAge.addTextChangedListener(who);
        int n = (int) Ledcap.partyOccasions();
        occasion = Math.min(Math.max(prefs.getInt("partyOccasion", 0), FAVOURITES), n - 1);
        MaterialButtonToggleGroup pick = findViewById(R.id.party_occasion);
        for (int i = 0; i <= n; i++) {
            int o = i < n ? i : FAVOURITES;
            MaterialButton b = new MaterialButton(this, null, com.google.android.material.R.attr.materialButtonOutlinedStyle);
            b.setId(View.generateViewId());
            b.setText(o == FAVOURITES ? "★" : Ledcap.partyOccasionName(o));
            if (o == FAVOURITES) b.setContentDescription("Favourites");
            b.setTag(o);
            pick.addView(b, new LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, o == FAVOURITES ? 0.45f : 1));
            if (o == occasion) pick.check(b.getId());
        }
        pick.addOnButtonCheckedListener((g, id, on) -> {
            if (!on) return;
            occasion = (int) g.findViewById(id).getTag();
            prefs.edit().putInt("partyOccasion", occasion).apply();
            if (query().isEmpty()) fillParty(); else partySearch.setText("");
        });
        partySearch.addTextChangedListener(watcher(() -> { hub.main.removeCallbacks(search); hub.main.postDelayed(search, 150); }));
        fillParty();
        if (hub.partyShow != null) partyPreview.play(hub.partyShow);
        else partyPreview.show(new byte[hub.panelW * hub.panelH * 4], hub.panelW, hub.panelH);
    }

    private String query() { return String.valueOf(partySearch.getText()).trim(); }

    /** The shows to list: search results, favourites, or the chosen occasion. */
    private List<Integer> shows() {
        List<Integer> l = new ArrayList<>();
        if (!query().isEmpty()) {
            for (String s : Ledcap.partyFind(query()).split(",")) if (!s.isEmpty()) l.add(Integer.parseInt(s));
        } else if (occasion == FAVOURITES) {
            for (String id : hub.favourites()) if (Ledcap.partyIndex(id) >= 0) l.add((int) Ledcap.partyIndex(id));
        } else {
            for (int i = 0; i < Ledcap.partyCount(); i++) if (Ledcap.partyOccasion(i) == occasion) l.add(i);
        }
        return l;
    }

    private void fillParty() {
        GridLayout anims = findViewById(R.id.party_anims), banners = findViewById(R.id.party_banners);
        anims.removeAllViews();
        banners.removeAllViews();
        List<Integer> shows = shows();
        Set<String> fav = hub.favourites();
        for (int i : shows) {
            GridLayout g = Ledcap.partyIsBanner(i) ? banners : anims;
            View tile = getLayoutInflater().inflate(R.layout.party_tile, g, false);
            tile.<TextView>findViewById(R.id.tile_title).setText(Ledcap.partyIcon(i) + " " + Ledcap.partyTitle(i));
            ImageView pic = tile.findViewById(R.id.tile_thumb);
            hub.thumb(i, (k, bm) -> pic.setImageBitmap(bm));
            MaterialButton star = tile.findViewById(R.id.tile_star);
            String id = Ledcap.partyID(i), title = Ledcap.partyTitle(i);
            setStar(star, title, fav.contains(id));
            star.setOnClickListener(v -> {
                Set<String> f = hub.favourites();
                boolean on = !f.remove(id);
                if (on) f.add(id);
                hub.saveStrings("favourites", f);
                if (occasion == FAVOURITES && query().isEmpty()) fillParty(); else setStar(star, title, on);
            });
            tile.setOnClickListener(v -> showParty(i));
            GridLayout.LayoutParams lp = new GridLayout.LayoutParams(GridLayout.spec(GridLayout.UNDEFINED), GridLayout.spec(GridLayout.UNDEFINED, 1f));
            lp.width = 0;
            lp.setMargins(dp(4), dp(4), dp(4), dp(4));
            g.addView(tile, lp);
        }
        for (GridLayout g : new GridLayout[]{anims, banners}) {
            if (g.getChildCount() % 2 == 1) { // keep a lone tile half width
                GridLayout.LayoutParams lp = new GridLayout.LayoutParams(GridLayout.spec(GridLayout.UNDEFINED), GridLayout.spec(GridLayout.UNDEFINED, 1f));
                lp.width = 0;
                lp.setMargins(dp(4), 0, dp(4), 0);
                g.addView(new View(this), lp);
            }
        }
        int a = anims.getChildCount() > 0 ? View.VISIBLE : View.GONE, b = banners.getChildCount() > 0 ? View.VISIBLE : View.GONE;
        findViewById(R.id.party_anims_title).setVisibility(a);
        findViewById(R.id.party_banners_title).setVisibility(b);
        findViewById(R.id.party_banners_note).setVisibility(b);
        TextView empty = findViewById(R.id.party_empty);
        empty.setVisibility(shows.isEmpty() ? View.VISIBLE : View.GONE);
        empty.setText(query().isEmpty() ? "No favourites yet. Tap the star on a show to keep it here." : "No show matches “" + query() + "”.");
    }

    private static void setStar(MaterialButton b, String title, boolean on) {
        b.setIconResource(on ? R.drawable.ic_star : R.drawable.ic_star_border);
        b.setContentDescription((on ? "Remove from favourites: " : "Add to favourites: ") + title);
    }

    private void buildPicturePage() {
        picPreview = findViewById(R.id.pic_preview);
        picInfo = findViewById(R.id.pic_info);
        findViewById(R.id.choose).setOnClickListener(v -> choosePicture());
        fitIdx = prefs.getInt("fit", 0);
        dropdown(findViewById(R.id.fit), FITS, fitIdx, i -> { fitIdx = i; renderPicture(); });
        picEffectMenu = findViewById(R.id.pic_effect);

        MaterialButtonToggleGroup mode = findViewById(R.id.pic_mode);
        mode.addOnButtonCheckedListener((g, id, on) -> { if (on) setDrawing(id == R.id.mode_draw); });
        drawing = prefs.getBoolean("drawing", false);
        mode.check(drawing ? R.id.mode_draw : R.id.mode_photo);
        setDrawing(drawing);
        if (hub.picBytes != null || hub.pictureError != null) { renderPicture(); pictureChanged(); }
        else picPreview.show(new byte[hub.panelW * hub.panelH * 4], hub.panelW, hub.panelH);
    }

    private void setDrawing(boolean on) {
        drawing = on;
        prefs.edit().putBoolean("drawing", on).apply();
        findViewById(R.id.draw_box).setVisibility(on ? View.VISIBLE : View.GONE);
        findViewById(R.id.photo_box).setVisibility(on ? View.GONE : View.VISIBLE);
        updateFab();
    }

    /** Offers only the effects this kind of cap can do. */
    private void updateEffects() {
        String keys = Ledcap.effects(hub.dialect());
        if (keys.equals(effectsFor)) return;
        effectsFor = keys;
        List<String> can = List.of(keys.split(","));
        if (!can.contains(effect)) effect = can.get(0);
        if (!can.contains(picEffect)) picEffect = "static";
        String[] names = can.stream().map(k -> EFFECTS[EFFECT_KEYS.indexOf(k)]).toArray(String[]::new);
        dropdown(effectMenu, names, can.indexOf(effect), i -> { effect = can.get(i); refreshPreview(); });
        dropdown(picEffectMenu, names, can.indexOf(picEffect), i -> picEffect = can.get(i));
        refreshPreview();
    }

    private void setEffect(MaterialAutoCompleteTextView menu, String key) { menu.setText(EFFECTS[EFFECT_KEYS.indexOf(key)], false); }

    private void buildSettingsPage() {
        bright = findViewById(R.id.bright);
        speed = findViewById(R.id.speed);
        bright.setValue(clamp(prefs.getInt("bright", 128), 1, 255));
        speed.setValue(clamp(prefs.getInt("speed", 128), 0, 255));
        bright.addOnSliderTouchListener(onRelease(v -> { prefs.edit().putInt("bright", v).apply(); hub.run(c -> c.brightness(v)); }));
        speed.addOnSliderTouchListener(onRelease(v -> { prefs.edit().putInt("speed", v).apply(); hub.run(c -> c.speed(v)); }));
        View on = findViewById(R.id.screen_on), off = findViewById(R.id.screen_off);
        on.setOnClickListener(v -> hub.run(c -> c.power(true)));
        off.setOnClickListener(v -> hub.run(c -> c.power(false)));
        needsCap.add(bright); needsCap.add(speed); needsCap.add(on); needsCap.add(off);

        heightEdit = findViewById(R.id.panel_h);
        widthEdit = findViewById(R.id.panel_w);
        heightEdit.setText(String.valueOf(hub.panelH));
        widthEdit.setText(String.valueOf(hub.panelW));
        TextWatcher sizeWatch = watcher(() -> { // wait until typing stops: "12" on the way to "128" would crop the drawing
            if (filling) return;
            hub.main.removeCallbacks(panelTyped);
            hub.main.postDelayed(panelTyped, 1200);
        });
        heightEdit.addTextChangedListener(sizeWatch);
        widthEdit.addTextChangedListener(sizeWatch);
        protoIdx = prefs.getInt("proto", 0);
        dropdown(findViewById(R.id.proto), PROTOCOLS, protoIdx, i -> {
            protoIdx = i;
            prefs.edit().putInt("proto", i).apply();
            hub.applyDialect();
            updateEffects();
        });

        this.<TextView>findViewById(R.id.version).setText("LED Cap " + Updater.currentVersion(this));
        findViewById(R.id.updates).setOnClickListener(v -> updater.check());
        findViewById(R.id.show_log).setOnClickListener(v -> showLog());
    }

    @Override protected void onNewIntent(Intent i) {
        super.onNewIntent(i);
        handleShare(i);
    }

    @Override protected void onStart() {
        super.onStart();
        playlist.start();
    }

    @Override protected void onStop() {
        playlist.stop();
        flushPanel();
        hub.saveDraft();
        prefs.edit().putString("lastText", String.valueOf(text.getText())).putString("colorName", color)
                .putString("effectKey", effect).putBoolean("thin", thin.isChecked()).apply();
        hub.saveStrings("wordColors", words);
        super.onStop();
    }

    @Override protected void onDestroy() {
        if (chooser != null) { // it opens again on the next screen
            chooser.setOnDismissListener(null);
            chooser.dismiss();
        }
        hub.main.removeCallbacks(panelTyped);
        hub.main.removeCallbacks(search);
        updater.stop();
        hub.detach(this, isFinishing());
        super.onDestroy();
    }

    // ------------------------------------------------------------------ connection

    private void connect(boolean choose) {
        this.choose = choose;
        String[] perms = {Manifest.permission.BLUETOOTH_SCAN, Manifest.permission.BLUETOOTH_CONNECT};
        for (String p : perms) {
            if (checkSelfPermission(p) != PackageManager.PERMISSION_GRANTED) {
                requestPermissions(perms, REQ_PERMS);
                return;
            }
        }
        hub.connect(choose);
    }

    @Override public void onRequestPermissionsResult(int code, String[] perms, int[] res) {
        super.onRequestPermissionsResult(code, perms, res);
        if (code != REQ_PERMS || res.length == 0) return;
        for (int r : res) {
            if (r != PackageManager.PERMISSION_GRANTED) {
                Snackbar s = Snackbar.make(fab, "LED Cap needs the Nearby devices permission to talk to the cap.", Snackbar.LENGTH_LONG);
                if (fab.isShown()) s.setAnchorView(fab);
                if (!shouldShowRequestPermissionRationale(Manifest.permission.BLUETOOTH_CONNECT)) { // Android won't ask again
                    s.setDuration(Snackbar.LENGTH_INDEFINITE).setAction("Settings", v -> startActivity(new Intent(
                            android.provider.Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:" + getPackageName()))));
                }
                s.show();
                return;
            }
        }
        connect(choose);
    }

    /** For the "playing" notification. Everything works without it. */
    void askNotifications() {
        if (!isDestroyed() && Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED
                && !prefs.getBoolean("askedNotify", false)) {
            prefs.edit().putBoolean("askedNotify", true).apply();
            requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, REQ_NOTIFY);
        }
    }

    @Override public void choose(List<BleCap.Found> caps) {
        String[] names = caps.stream().map(f -> f.name + "\n" + f.address()
                + (f.address().equals(prefs.getString("cap", "")) ? " · last used" : "")).toArray(String[]::new);
        boolean[] done = {false};
        if (chooser != null) chooser.setOnDismissListener(null);
        if (chooser != null) chooser.dismiss();
        chooser = new MaterialAlertDialogBuilder(this).setTitle("Which cap is yours?")
                .setItems(names, (d, i) -> { done[0] = true; hub.choose(caps.get(i)); })
                .setNegativeButton("Cancel", null)
                .setOnDismissListener(d -> { chooser = null; if (!done[0]) hub.disconnect(); })
                .show();
    }

    /** Shows the hub's state. */
    @Override public void refresh() {
        toolbar.setSubtitle(hub.status);
        for (View v : needsCap) v.setEnabled(hub.connected);
        boolean link = hub.connected || hub.connecting;
        MenuItem m = toolbar.getMenu().findItem(R.id.action_connect);
        m.setTitle(hub.connected ? "Disconnect" : hub.connecting ? "Stop connecting" : "Connect");
        m.setIcon(link ? R.drawable.ic_close : R.drawable.ic_bluetooth);
        if (hub.busy && hub.percent >= 0) {
            if (progress.isIndeterminate()) { progress.setVisibility(View.INVISIBLE); progress.setIndeterminate(false); }
            progress.setProgressCompat(hub.percent, false);
            progress.setVisibility(View.VISIBLE);
        } else if (hub.connecting) {
            if (!progress.isIndeterminate()) { progress.setVisibility(View.INVISIBLE); progress.setIndeterminate(true); }
            progress.setVisibility(View.VISIBLE);
        } else {
            progress.setVisibility(View.INVISIBLE);
        }
        if (hub.connected && !heightEdit.hasFocus() && !widthEdit.hasFocus()
                && !(hub.panelH + "x" + hub.panelW).equals(heightEdit.getText() + "x" + widthEdit.getText())) {
            filling = true;
            heightEdit.setText(String.valueOf(hub.panelH));
            widthEdit.setText(String.valueOf(hub.panelW));
            filling = false;
            hub.main.removeCallbacks(panelTyped);
            refreshPreview();
            renderPicture();
            fillParty();
            draw.update();
        }
        if (hub.partyInfo != null) partyInfo.setText(hub.partyInfo);
        updateEffects();
        updateFab();
        playlist.refresh();
    }

    // ------------------------------------------------------------------ message

    private void panelTyped() {
        readPanel();
        refreshPreview();
        renderPicture();
        fillParty();
        draw.update();
    }

    /** Applies a panel size that was typed just now. */
    private void flushPanel() {
        if (!hub.main.hasCallbacks(panelTyped)) return;
        hub.main.removeCallbacks(panelTyped);
        panelTyped();
    }

    private void readPanel() {
        try {
            int h = Integer.parseInt(String.valueOf(heightEdit.getText()).trim());
            int w = Integer.parseInt(String.valueOf(widthEdit.getText()).trim());
            if (h >= 8 && h % 8 == 0 && h <= 64 && w >= 8 && w <= 1024) {
                hub.setPanel(h, w);
            }
        } catch (NumberFormatException ignored) { }
    }

    private Message current() {
        Message m = new Message();
        m.text = String.valueOf(text.getText());
        m.color = color;
        m.words.addAll(words);
        m.effect = effect;
        m.thin = thin.isChecked();
        return m;
    }

    private void refreshPreview() {
        if (thin == null) return;
        try {
            preview.play(current().render(hub.panelH, hub.panelW).show(effect, hub.panelW));
            textLayout.setError(null);
        } catch (Exception e) {
            textLayout.setError(e.getMessage());
        }
    }

    private void sendText() {
        Message m = current();
        if (m.text.trim().isEmpty()) return;
        final Image img;
        try { img = m.render(hub.panelH, hub.panelW); } catch (Exception e) { message(e.getMessage()); return; }
        int len = m.text.codePointCount(0, m.text.length()), sp = hub.speed(), w = hub.panelW;
        hub.send((c, p) -> c.sendText(img, len, m.effect, w, sp, p), told("Sent to the cap"));
    }

    private Hub.Done told(String done) { return err -> hub.message(err == null ? done : "Failed: " + err); }

    private void saveMessage() {
        Message m = current();
        m.text = m.text.trim();
        if (m.text.isEmpty()) return;
        List<Message> l = hub.messages();
        l.removeIf(o -> o.json().toString().equals(m.json().toString()));
        l.add(0, m);
        while (l.size() > 50) l.remove(l.size() - 1);
        hub.saveMessages(l);
        drawSaved();
        message("Saved with its colours and effect");
    }

    private void load(Message m) {
        color = m.color;
        words.clear();
        words.addAll(m.words);
        word = -1;
        colors.select(color);
        thin.setChecked(m.thin);
        if (List.of(effectsFor.split(",")).contains(m.effect)) {
            effect = m.effect;
            setEffect(effectMenu, effect);
        }
        text.setText(m.text);
    }

    private void drawSaved() {
        savedBox.removeAllViews();
        List<Message> all = hub.messages();
        ((View) savedBox.getParent()).setVisibility(all.isEmpty() ? View.GONE : View.VISIBLE);
        savedEmpty.setVisibility(all.isEmpty() ? View.VISIBLE : View.GONE);
        for (int i = 0; i < all.size(); i++) {
            int k = i;
            Message m = all.get(i);
            View row = getLayoutInflater().inflate(R.layout.saved_item, savedBox, false);
            int e = Math.max(EFFECT_KEYS.indexOf(m.effect), 0);
            row.<TextView>findViewById(R.id.saved_text).setText(m.text);
            row.<TextView>findViewById(R.id.saved_style).setText((m.words.isEmpty() ? m.color : "Several colours") + " · " + EFFECTS[e]);
            row.setOnClickListener(v -> load(m));
            row.findViewById(R.id.saved_delete).setOnClickListener(v -> {
                List<Message> l = hub.messages();
                if (k < l.size()) l.remove(k);
                hub.saveMessages(l);
                drawSaved();
                Snackbar.make(fab, "Deleted", Snackbar.LENGTH_LONG).setAnchorView(fab).setAction("Undo", u -> {
                    List<Message> back = hub.messages();
                    back.add(Math.min(k, back.size()), m);
                    hub.saveMessages(back);
                    drawSaved();
                }).show();
            });
            savedBox.addView(row);
        }
    }

    // ------------------------------------------------------------------ party shows

    private void surprise() {
        List<Integer> l = shows();
        if (l.isEmpty()) { message("There's nothing here to pick from."); return; }
        showParty(l.get((int) (Math.random() * l.size())));
    }

    private void showParty(int i) {
        String title = Ledcap.partyTitle(i);
        final Show show;
        try {
            show = hub.build("party:" + Ledcap.partyID(i));
        } catch (Exception e) {
            partyInfo.setText(e.getMessage());
            return;
        }
        hub.partyShow = show;
        partyPreview.play(show);
        this.<androidx.core.widget.NestedScrollView>findViewById(R.id.page_party).smoothScrollTo(0, 0);
        if (!hub.connected) {
            partyInfo.setText(hub.partyInfo = title + ": preview only. Connect the cap to show it.");
            return;
        }
        if (hub.busy) { message("Still sending the last one…"); return; }
        hub.partyInfo = "Sending " + title + "…";
        int sp = hub.speed();
        hub.send((c, p) -> c.sendShow(show, sp, p), err -> hub.partyInfo = err == null ? title + " is on the cap ✓" : title + " failed: " + err);
    }

    // ------------------------------------------------------------------ picture

    @SuppressWarnings("deprecation")
    private void choosePicture() {
        Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT);
        i.addCategory(Intent.CATEGORY_OPENABLE);
        i.setType("image/*");
        try {
            startActivityForResult(i, REQ_PICTURE);
        } catch (ActivityNotFoundException e) {
            message("This phone has no app to choose pictures with.");
        }
    }

    @Override protected void onActivityResult(int req, int res, Intent data) {
        super.onActivityResult(req, res, data);
        if (req == REQ_PICTURE && res == RESULT_OK && data != null && data.getData() != null) {
            loadPicture(data.getData());
        }
    }

    private void handleShare(Intent i) {
        if (i != null && Intent.ACTION_SEND.equals(i.getAction()) && i.getType() != null && i.getType().startsWith("image/")) {
            Uri u = IntentCompat.getParcelableExtra(i, Intent.EXTRA_STREAM, Uri.class);
            if (u != null) {
                nav.setSelectedItemId(R.id.nav_picture);
                loadPicture(u);
            }
        }
    }

    private void loadPicture(Uri uri) {
        this.<MaterialButtonToggleGroup>findViewById(R.id.pic_mode).check(R.id.mode_photo);
        hub.loadPicture(uri, fitIdx);
    }

    private void renderPicture() {
        prefs.edit().putInt("fit", fitIdx).apply();
        hub.renderPicture(fitIdx);
    }

    @Override public void pictureChanged() {
        if (hub.picture != null) showPicture();
        else if (hub.pictureError != null) {
            picInfo.setText(hub.pictureError);
            picPreview.show(new byte[hub.panelW * hub.panelH * 4], hub.panelW, hub.panelH);
        }
    }

    private void showPicture() {
        Picture p = hub.picture;
        long n = p.frames();
        String info = p.width() + "×" + hub.panelH;
        if (n > 1) info += ", " + n + " frames (animation)";
        else if (p.width() > hub.panelW) {
            info += ", wider than the screen: pick a scroll effect";
            if (picEffect.equals("static")) { picEffect = "left"; if (!effectsFor.isEmpty()) setEffect(picEffectMenu, picEffect); }
        }
        picInfo.setText(info);
        picPreview.play(p, hub.panelH);
    }

    private void sendPicture() {
        Picture p = hub.picture;
        if (p == null) { message("Choose a picture first."); return; }
        String mode = picEffect;
        int sp = hub.speed();
        hub.send((c, pr) -> c.sendPicture(p, mode, sp, pr), told("Picture sent"));
    }

    private void sendDrawing() {
        Show s = draw.show();
        int sp = hub.speed();
        hub.send((c, pr) -> c.sendShow(s, sp, pr), told("Drawing sent"));
    }

    // ------------------------------------------------------------------ log

    private void showLog() {
        TextView t = new TextView(this);
        t.setTypeface(Typeface.MONOSPACE);
        t.setTextSize(11);
        t.setTextIsSelectable(true);
        t.setText(hub.log.isEmpty() ? "Nothing yet. Connect the cap to see what's sent and received." : String.join("\n", hub.log));
        t.setPadding(dp(24), dp(8), dp(24), 0);
        ScrollView s = new ScrollView(this);
        s.addView(t);
        new MaterialAlertDialogBuilder(this)
                .setTitle("Bluetooth log")
                .setView(s)
                .setPositiveButton("Close", null)
                .setNeutralButton("Copy", (d, w) -> {
                    getSystemService(ClipboardManager.class).setPrimaryClip(ClipData.newPlainText("LED Cap log", String.join("\n", hub.log)));
                    message("Log copied");
                })
                .show();
    }

    // ------------------------------------------------------------------ small helpers

    @Override public void message(String m) {
        Snackbar s = Snackbar.make(fab, m, Snackbar.LENGTH_LONG);
        if (fab.isShown()) s.setAnchorView(fab);
        s.show();
    }

    interface IntFn { void apply(int v); }

    /** An exposed dropdown menu (Material's replacement for a spinner). */
    void dropdown(MaterialAutoCompleteTextView v, String[] items, int sel, IntFn onPick) {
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

    private static float clamp(int v, int lo, int hi) { return Math.max(lo, Math.min(hi, v)); }

    int dp(int v) { return (int) TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, v, getResources().getDisplayMetrics()); }
}
