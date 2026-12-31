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
import android.view.Menu;
import android.view.MenuItem;
import android.view.View;
import android.view.inputmethod.EditorInfo;
import android.widget.GridLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

import androidx.activity.OnBackPressedCallback;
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
 * settings, overflow menu), bottom navigation between Count 27, Shows and Create,
 * a floating action button for the page's main action, and a bar with what's on
 * the cap now.
 */
public class MainActivity extends AppCompatActivity implements Hub.Ui {
    private static final int REQ_PERMS = 1, REQ_PICTURE = 2, REQ_NOTIFY = 3;
    private static final String[] EFFECTS = {"Scroll left", "Scroll right", "Scroll up", "Scroll down", "Static", "Snowflake", "Picture", "Laser"};
    private static final List<String> EFFECT_KEYS = List.of("left", "right", "up", "down", "static", "snow", "picture", "laser");
    private static final String[] FITS = {"Fit whole picture", "Fill screen (crop)", "Fit height (for scrolling)"};
    private static final String[] PROTOCOLS = {"Automatic (from the cap's name)", "iLed (iLedHat…)", "CoolLEDX"};
    private static final int PAGE_TEXT = 0, PAGE_PARTY = 1, PAGE_PICTURE = 2, PAGE_PLAYLIST = 3, PAGE_SETTINGS = 4, PAGE_COUNT = 5;
    private static final int PAGES = 6;

    /** The tab a page belongs to; Settings opens from the top bar instead. */
    private static int navOf(int page) { return page == PAGE_COUNT ? R.id.nav_count : page == PAGE_PARTY || page == PAGE_PLAYLIST ? R.id.nav_party : R.id.nav_create; }

    private Hub hub;
    private SharedPreferences prefs;
    private Updater updater;

    private MaterialToolbar toolbar;
    private LinearProgressIndicator progress;
    private ExtendedFloatingActionButton fab;
    private BottomNavigationView nav;
    private View[] pages;
    private int page;
    private boolean drawing, choose, marking, typing;

    private TextInputLayout textLayout;
    private TextInputEditText text, heightEdit, widthEdit, partyName, partySearch;
    private MaterialAutoCompleteTextView effectMenu, picEffectMenu;
    private String color = "white", effect = "left", picEffect = "static", effectsFor = "";
    private final List<String> words = new ArrayList<>(); // colour per word
    private int word = -1; // the word being coloured, -1 for all
    private ColorChips colors;
    private ChipGroup wordChips;
    private int fitIdx, protoIdx;
    private int group = -2; // on the Shows page: -2 best, -1 all, then the groups
    private final List<Integer> listed = new ArrayList<>(); // the shows on the page, in order
    private final List<ClipView> clips = new ArrayList<>();
    private int turn, named = -1; // named: the show the name box is for
    private boolean started;
    private final Runnable turner = this::turn;
    private View now;
    private TextView nowLabel, nowTitle;
    private MaterialSwitch thin;
    private LedView preview, picPreview, partyPreview;
    private Slider bright, speed;
    private LinearLayout savedBox;
    private TextView savedEmpty, picInfo, partyInfo;
    private final List<View> needsCap = new ArrayList<>();
    private DrawPage draw;
    private PlaylistPage playlist;
    private CountPage count;
    private int tab; // the page to go back to from Settings
    private final OnBackPressedCallback back = new OnBackPressedCallback(false) {
        @Override public void handleOnBackPressed() { showPage(tab); }
    };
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
        pages = new View[]{findViewById(R.id.page_text), findViewById(R.id.page_party), findViewById(R.id.page_picture), findViewById(R.id.page_playlist), findViewById(R.id.page_settings), findViewById(R.id.page_count)};
        applyInsets();
        now = findViewById(R.id.now);
        nowLabel = findViewById(R.id.now_label);
        nowTitle = findViewById(R.id.now_title);
        findViewById(R.id.now_stop).setOnClickListener(v -> hub.stopNow());
        findViewById(R.id.now_next).setOnClickListener(v -> nextNow());
        this.<MaterialButtonToggleGroup>findViewById(R.id.sub_shows).addOnButtonCheckedListener((g, id, on) -> {
            if (on && !marking) showPage(id == R.id.sub_party ? PAGE_PARTY : PAGE_PLAYLIST);
        });
        this.<MaterialButtonToggleGroup>findViewById(R.id.sub_create).addOnButtonCheckedListener((g, id, on) -> {
            if (!on || marking) return;
            if (id != R.id.sub_text) setDrawing(id == R.id.sub_draw);
            showPage(id == R.id.sub_text ? PAGE_TEXT : PAGE_PICTURE);
        });

        buildTextPage();
        buildPartyPage();
        buildPicturePage();
        buildSettingsPage();
        draw = new DrawPage(this, hub);
        playlist = new PlaylistPage(this, hub);
        count = new CountPage(this, hub);
        getOnBackPressedDispatcher().addCallback(this, back);

        nav.setOnItemSelectedListener(item -> {
            int id = item.getItemId();
            if (page == PAGE_SETTINGS || id != navOf(page)) {
                showPage(id == R.id.nav_count ? PAGE_COUNT : id == R.id.nav_party ? prefs.getInt("subShows", PAGE_PARTY) : prefs.getInt("subCreate", PAGE_TEXT));
            }
            return true;
        });
        fab.setOnClickListener(v -> onFab());
        // A fresh start opens the countdowns; a rebuilt screen stays where it was.
        int start = b == null ? PAGE_COUNT : Math.min(Math.max(prefs.getInt("page", PAGE_COUNT), 0), PAGES - 1);
        tab = Math.min(Math.max(prefs.getInt("tab", PAGE_COUNT), 0), PAGES - 1);
        if (tab == PAGE_SETTINGS) tab = PAGE_COUNT;
        showPage(start);

        hub.attach(this);
        refresh();
        if (b == null) {
            handleShare(getIntent());
            autoConnect();
        }
    }

    /** Finds the cap when the app opens. The Bluetooth permission is asked for only once this way. */
    private void autoConnect() {
        if (hub.connected || hub.connecting) return;
        boolean may = checkSelfPermission(Manifest.permission.BLUETOOTH_SCAN) == PackageManager.PERMISSION_GRANTED
                && checkSelfPermission(Manifest.permission.BLUETOOTH_CONNECT) == PackageManager.PERMISSION_GRANTED;
        if (!may && prefs.getBoolean("askedBluetooth", false)) return;
        prefs.edit().putBoolean("askedBluetooth", true).apply();
        connect(false);
    }

    /** Edge to edge: the app bar takes the status bar, the bottom bar the navigation bar, the keyboard pushes the content up. */
    private void applyInsets() {
        AppBarLayout appbar = findViewById(R.id.appbar);
        ViewCompat.setOnApplyWindowInsetsListener(findViewById(R.id.root), (v, wi) -> {
            Insets bars = wi.getInsets(WindowInsetsCompat.Type.systemBars() | WindowInsetsCompat.Type.displayCutout());
            Insets ime = wi.getInsets(WindowInsetsCompat.Type.ime());
            typing = ime.bottom > bars.bottom;
            appbar.setPadding(bars.left, bars.top, bars.right, 0);
            nav.setVisibility(typing ? View.GONE : View.VISIBLE);
            if (now != null && playlist != null) refreshNow();
            v.setPadding(0, 0, 0, typing ? ime.bottom : 0);
            return wi;
        });
    }

    private void showPage(int p) {
        flushPanel();
        page = p;
        if (p != PAGE_SETTINGS) tab = p;
        SharedPreferences.Editor e = prefs.edit().putInt("page", p).putInt("tab", tab);
        if (p == PAGE_PARTY || p == PAGE_PLAYLIST) e.putInt("subShows", p);
        if (p == PAGE_TEXT || p == PAGE_PICTURE) e.putInt("subCreate", p);
        e.apply();
        back.setEnabled(p == PAGE_SETTINGS);
        markTab();
        for (int i = 0; i < pages.length; i++) pages[i].setVisibility(i == p ? View.VISIBLE : View.GONE);
        updateFab();
        refreshNow();
        turn();
    }

    /** Marks the open tab and its part. Settings isn't one of the tabs, so none is marked while it's open. */
    private void markTab() {
        Menu m = nav.getMenu();
        boolean none = page == PAGE_SETTINGS;
        m.setGroupCheckable(0, true, !none);
        if (!none) m.findItem(navOf(page)).setChecked(true);
        else for (int i = 0; i < m.size(); i++) m.getItem(i).setChecked(false);
        MaterialButtonToggleGroup shows = findViewById(R.id.sub_shows), create = findViewById(R.id.sub_create);
        boolean inShows = page == PAGE_PARTY || page == PAGE_PLAYLIST, inCreate = page == PAGE_TEXT || page == PAGE_PICTURE;
        shows.setVisibility(inShows ? View.VISIBLE : View.GONE);
        create.setVisibility(inCreate ? View.VISIBLE : View.GONE);
        marking = true;
        if (inShows) shows.check(page == PAGE_PARTY ? R.id.sub_party : R.id.sub_playlist);
        if (inCreate) create.check(page == PAGE_TEXT ? R.id.sub_text : drawing ? R.id.sub_draw : R.id.sub_photo);
        marking = false;
    }

    /** The bar above the tabs: what's on the cap, with Stop and Next. */
    private void refreshNow() {
        boolean armed = hub.stage.armed(), testing = armed && hub.testing(), playing = hub.stage.playing();
        String warm = hub.stage.warm(), title = hub.stage.title(), label = "On the cap now", what = "";
        boolean stop = true, next = false;
        if (!hub.connected) what = "";
        else if (testing) { what = "Countdown test"; }
        else if (playing) { what = title.isEmpty() ? "Playlist" : title; label = "Playlist"; next = true; }
        else if (armed && hub.stage.atMillis() - System.currentTimeMillis() < Ledcap.sequenceLeadMillis()) { what = "Countdown"; stop = false; }
        else if (!hub.now.isEmpty()) { what = hub.now; next = hub.nowShow >= 0; }
        else if (armed && !warm.isEmpty()) { what = warm; label = "Until the countdown"; stop = false; }
        boolean show = !what.isEmpty() && page != PAGE_SETTINGS && !typing;
        now.setVisibility(show ? View.VISIBLE : View.GONE);
        nowLabel.setText(label);
        nowTitle.setText(what);
        View s = findViewById(R.id.now_stop), n = findViewById(R.id.now_next);
        s.setVisibility(stop ? View.VISIBLE : View.GONE);
        n.setVisibility(next ? View.VISIBLE : View.GONE);
        s.setEnabled(!hub.busy);
        n.setEnabled(!hub.busy);
    }

    private void nextNow() {
        if (hub.stage.playing()) { hub.stage.next(); return; }
        if (listed.isEmpty()) return;
        showParty(listed.get((listed.indexOf(hub.nowShow) + 1) % listed.size()), false);
    }

    /** The floating button is the page's main action: Connect first, then Send. */
    void updateFab() {
        if (page == PAGE_SETTINGS || page == PAGE_COUNT) { fab.hide(); return; } // Count 27 has its own big button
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
        } else if (id == R.id.action_settings) {
            showPage(PAGE_SETTINGS);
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
        text.setText(prefs.getString("lastText", "HAPPY NEW YEAR 2027"));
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
        partySearch = findViewById(R.id.party_search);
        partyName.setText(prefs.getString("partyName", ""));
        partyName.addTextChangedListener(watcher(() -> prefs.edit().putString("partyName", String.valueOf(partyName.getText())).apply()));
        partyName.setOnEditorActionListener((v, id, ev) -> { sendNamed(); return true; });
        this.<TextInputLayout>findViewById(R.id.party_name_box).setEndIconOnClickListener(v -> sendNamed());
        ChipGroup groups = findViewById(R.id.party_groups);
        String[] names = Ledcap.partyGroups().split(",");
        group = Math.min(prefs.getInt("showGroup", -2), names.length - 1);
        for (int i = -2; i < names.length; i++) {
            Chip c = (Chip) getLayoutInflater().inflate(R.layout.group_chip, groups, false);
            c.setText(i == -2 ? "Best" : i == -1 ? "All" : names[i]);
            c.setId(View.generateViewId());
            c.setTag(i);
            groups.addView(c);
            if (i == group) groups.check(c.getId());
        }
        groups.setOnCheckedStateChangeListener((g, ids) -> {
            if (ids.isEmpty()) return;
            group = (int) g.findViewById(ids.get(0)).getTag();
            prefs.edit().putInt("showGroup", group).apply();
            if (query().isEmpty()) fillParty(); else showSearch(false);
        });
        findViewById(R.id.party_more).setOnClickListener(v -> groups.check(groups.findViewWithTag(-1).getId()));
        findViewById(R.id.party_find).setOnClickListener(v -> showSearch(findViewById(R.id.party_search_box).getVisibility() != View.VISIBLE));
        partySearch.addTextChangedListener(watcher(() -> { hub.main.removeCallbacks(search); hub.main.postDelayed(search, 150); }));
        fillParty();
        if (hub.partyShow != null) partyPreview.play(hub.partyShow);
        ((View) partyPreview.getParent()).setVisibility(hub.partyShow != null ? View.VISIBLE : View.GONE); // no empty screen before the first show
    }

    private String query() { return String.valueOf(partySearch.getText()).trim(); }

    private void searchBox(boolean on) {
        findViewById(R.id.party_search_box).setVisibility(on ? View.VISIBLE : View.GONE);
        MaterialButton b = findViewById(R.id.party_find);
        b.setIconResource(on ? R.drawable.ic_close : R.drawable.ic_search);
        b.setContentDescription(on ? "Close search" : "Search shows");
    }

    private void showSearch(boolean on) {
        searchBox(on);
        if (on) keyboard(partySearch, true);
        else {
            keyboard(partySearch, false);
            partySearch.setText("");
            fillParty();
        }
    }

    private void keyboard(View v, boolean on) {
        android.view.inputmethod.InputMethodManager m = getSystemService(android.view.inputmethod.InputMethodManager.class);
        if (on) { v.requestFocus(); v.post(() -> m.showSoftInput(v, 0)); }
        else { m.hideSoftInputFromWindow(v.getWindowToken(), 0); v.clearFocus(); }
    }

    private static List<Integer> numbers(String ids) {
        List<Integer> l = new ArrayList<>();
        for (String id : ids.split(",")) if (Ledcap.partyIndex(id) >= 0) l.add((int) Ledcap.partyIndex(id));
        return l;
    }

    private void fillParty() {
        LinearLayout box = findViewById(R.id.party_list);
        box.removeAllViews();
        clips.clear();
        listed.clear();
        Set<String> fav = hub.favourites();
        String[] names = Ledcap.partyGroups().split(",");
        boolean searching = !query().isEmpty();
        if (searching) {
            searchBox(true); // also when Android brings the text back after a dark mode change
            List<Integer> l = new ArrayList<>();
            for (String s : Ledcap.partyFind(query()).split(",")) if (!s.isEmpty()) l.add(Integer.parseInt(s));
            section(box, "", l, fav);
        } else if (group >= 0) {
            List<Integer> l = numbers(Ledcap.partyGroup(group));
            l.sort((a, b) -> Boolean.compare(fav.contains(Ledcap.partyID(b)), fav.contains(Ledcap.partyID(a)))); // favourites first
            section(box, "", l, fav);
        } else {
            section(box, "★ Favourites", numbers(String.join(",", fav)), fav);
            for (int i = group == -2 ? -1 : 0; i < (group == -2 ? 0 : names.length); i++) {
                List<Integer> l = numbers(Ledcap.partyGroup(i));
                l.removeAll(listed); // they're under Favourites already
                section(box, i < 0 ? "Best of 2027" : names[i], l, fav);
            }
        }
        MaterialButton more = findViewById(R.id.party_more);
        more.setVisibility(!searching && group == -2 ? View.VISIBLE : View.GONE);
        more.setText("See all " + Ledcap.partyCount());
        TextView empty = findViewById(R.id.party_empty);
        empty.setVisibility(listed.isEmpty() ? View.VISIBLE : View.GONE);
        empty.setText("No show matches “" + query() + "”.");
        turn();
    }

    /** Adds a title and a grid of shows. */
    private void section(LinearLayout box, String name, List<Integer> shows, Set<String> fav) {
        if (shows.isEmpty()) return;
        listed.addAll(shows);
        if (!name.isEmpty()) {
            TextView t = (TextView) getLayoutInflater().inflate(R.layout.section_title, box, false);
            t.setText(name);
            box.addView(t);
        }
        GridLayout g = new GridLayout(this);
        g.setColumnCount(2);
        box.addView(g);
        for (int i : shows) {
            View tile = getLayoutInflater().inflate(R.layout.party_tile, g, false);
            tile.<TextView>findViewById(R.id.tile_title).setText(Ledcap.partyIcon(i) + " " + Ledcap.partyTitle(i));
            ClipView pic = tile.findViewById(R.id.tile_thumb);
            clips.add(pic);
            hub.clip(i, pic::set);
            MaterialButton star = tile.findViewById(R.id.tile_star);
            String id = Ledcap.partyID(i), title = Ledcap.partyTitle(i);
            setStar(star, title, fav.contains(id));
            star.setOnClickListener(v -> {
                Set<String> f = hub.favourites();
                boolean on = !f.remove(id);
                if (on) f.add(id);
                hub.saveStrings("favourites", f);
                if (query().isEmpty()) fillParty(); else setStar(star, title, on);
            });
            tile.setOnClickListener(v -> pickParty(i));
            GridLayout.LayoutParams lp = new GridLayout.LayoutParams(GridLayout.spec(GridLayout.UNDEFINED), GridLayout.spec(GridLayout.UNDEFINED, 1f));
            lp.width = 0;
            lp.setMargins(dp(4), dp(4), dp(4), dp(4));
            g.addView(tile, lp);
        }
        if (shows.size() % 2 == 1) { // keep a lone tile half width
            GridLayout.LayoutParams lp = new GridLayout.LayoutParams(GridLayout.spec(GridLayout.UNDEFINED), GridLayout.spec(GridLayout.UNDEFINED, 1f));
            lp.width = 0;
            lp.setMargins(dp(4), 0, dp(4), 0);
            g.addView(new View(this), lp);
        }
    }

    /** Moves the pictures on the Shows page while it's open. */
    private void turn() {
        hub.main.removeCallbacks(turner);
        if (!started || page != PAGE_PARTY || !android.animation.ValueAnimator.areAnimatorsEnabled()) return;
        turn++;
        for (ClipView c : clips) c.turn(turn);
        hub.main.postDelayed(turner, 150);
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

        drawing = prefs.getBoolean("drawing", false);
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
        count.start();
        started = true;
        turn();
    }

    @Override protected void onStop() {
        count.stop();
        started = false;
        hub.main.removeCallbacks(turner);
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
            count.preview();
        }
        if (hub.partyInfo != null) partyInfo.setText(hub.partyInfo);
        updateEffects();
        updateFab();
        playlist.refresh();
        count.refresh();
        refreshNow();
    }

    // ------------------------------------------------------------------ message

    private void panelTyped() {
        readPanel();
        refreshPreview();
        renderPicture();
        fillParty();
        draw.update();
        count.preview();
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
        hub.send("Message: " + m.text.trim(), -1, (c, p) -> c.sendText(img, len, m.effect, w, sp, p), told("Sent to the cap"));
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
        if (listed.isEmpty()) { message("There's nothing here to pick from."); return; }
        showParty(listed.get((int) (Math.random() * listed.size())), true);
    }

    /** A tap on a show. One with a place for a name asks for it first. */
    private void pickParty(int i) {
        boolean uses = Ledcap.partyUsesName(Ledcap.partyID(i));
        findViewById(R.id.party_name_box).setVisibility(uses ? View.VISIBLE : View.GONE);
        named = uses ? i : -1;
        if (uses && String.valueOf(partyName.getText()).trim().isEmpty()) {
            partyInfo.setText(hub.partyInfo = "Type a name, then send. It also works without one.");
            top();
            keyboard(partyName, true);
            return;
        }
        showParty(i, true);
    }

    private void sendNamed() {
        keyboard(partyName, false);
        if (named >= 0) showParty(named, true);
    }

    private void top() { this.<androidx.core.widget.NestedScrollView>findViewById(R.id.page_party).smoothScrollTo(0, 0); }

    private void showParty(int i, boolean scroll) {
        String title = Ledcap.partyTitle(i);
        final Show show;
        try {
            show = hub.build("party:" + Ledcap.partyID(i));
        } catch (Exception e) {
            partyInfo.setText(e.getMessage());
            return;
        }
        hub.partyShow = show;
        ((View) partyPreview.getParent()).setVisibility(View.VISIBLE);
        partyPreview.play(show);
        if (scroll) top();
        if (!hub.connected) {
            partyInfo.setText(hub.partyInfo = title + ": preview only. Connect the cap to show it.");
            return;
        }
        if (hub.busy) { message("Still sending the last one…"); return; }
        hub.partyInfo = "Sending " + title + "…";
        int sp = hub.speed();
        hub.send(title, i, (c, p) -> c.sendShow(show, sp, p), err -> hub.partyInfo = err == null ? title + " is on the cap ✓" : title + " failed: " + err);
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
                loadPicture(u);
                showPage(PAGE_PICTURE);
            }
        }
    }

    private void loadPicture(Uri uri) {
        setDrawing(false);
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
        hub.send("Your picture", -1, (c, pr) -> c.sendPicture(p, mode, sp, pr), told("Picture sent"));
    }

    private void sendDrawing() {
        Show s = draw.show();
        int sp = hub.speed();
        hub.send("Your drawing", -1, (c, pr) -> c.sendShow(s, sp, pr), told("Drawing sent"));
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
