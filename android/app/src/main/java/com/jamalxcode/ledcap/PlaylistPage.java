package com.jamalxcode.ledcap;

import android.graphics.Typeface;
import android.text.format.DateFormat;
import android.text.format.DateUtils;
import android.view.View;
import android.widget.LinearLayout;
import android.widget.TextView;

import com.google.android.material.button.MaterialButton;
import com.google.android.material.materialswitch.MaterialSwitch;
import com.google.android.material.timepicker.MaterialTimePicker;
import com.google.android.material.timepicker.TimeFormat;
import com.jamalxcode.ledcap.core.ledcap.Ledcap;
import com.jamalxcode.ledcap.core.ledcap.Show;

import java.util.Calendar;
import java.util.Collections;
import java.util.List;
import java.util.Locale;

/** The Playlist page: a countdown to a time of day, and shows that take turns. */
final class PlaylistPage {
    private static final String[] EVERY = {"15 seconds", "30 seconds", "1 minute", "2 minutes", "5 minutes", "10 minutes"};
    private static final int[] SECONDS = {15, 30, 60, 120, 300, 600};
    private static final String TIME_TAG = "time";

    private final MainActivity a;
    private final Hub hub;
    private final TextView cdStatus, cdNote, status;
    private final MaterialButton time, midnight, then, start, next;
    private final LinearLayout items;
    private final LedView show;
    private final MaterialButton tryIt;
    private int lastIndex = -2, plays, style, previews;
    private boolean started;
    private final Runnable tick = this::tick;

    PlaylistPage(MainActivity a, Hub hub) {
        this.a = a;
        this.hub = hub;
        cdStatus = a.findViewById(R.id.cd_status);
        cdNote = a.findViewById(R.id.cd_note);
        status = a.findViewById(R.id.pl_status);
        time = a.findViewById(R.id.cd_time);
        midnight = a.findViewById(R.id.cd_midnight);
        then = a.findViewById(R.id.cd_then);
        start = a.findViewById(R.id.cd_start);
        next = a.findViewById(R.id.pl_next);
        show = a.findViewById(R.id.cd_preview);
        tryIt = a.findViewById(R.id.cd_try);

        String[] styles = new String[(int) Ledcap.sequenceCount() + 1];
        styles[0] = "Just 10…1";
        for (int i = 1; i < styles.length; i++) styles[i] = Ledcap.sequenceIcon(i - 1) + "  " + Ledcap.sequenceTitle(i - 1);
        style = Math.min(Math.max(hub.prefs.getInt("cdStyle", 1), 0), styles.length - 1);
        a.dropdown(a.findViewById(R.id.cd_style), styles, style, i -> {
            style = i;
            hub.prefs.edit().putInt("cdStyle", i).apply();
            preview();
            if (hub.stage.armed()) { // use it at once if there's still time
                if (hub.stage.atMillis() - System.currentTimeMillis() < Ledcap.sequenceLeadMillis()) a.message("It has started, so the new style is for next time.");
                else arm(hub.stage.atMillis());
            }
            refresh();
        });
        tryIt.setOnClickListener(v -> arm((System.currentTimeMillis() + 75000) / 1000 * 1000));
        preview();
        items = a.findViewById(R.id.pl_items);

        time.setOnClickListener(v -> {
            MaterialTimePicker p = new MaterialTimePicker.Builder().setTitleText("Reach zero at")
                    .setTimeFormat(DateFormat.is24HourFormat(a) ? TimeFormat.CLOCK_24H : TimeFormat.CLOCK_12H)
                    .setHour(hour()).setMinute(minute()).build();
            wire(p);
            p.show(a.getSupportFragmentManager(), TIME_TAG);
        });
        MaterialTimePicker open = (MaterialTimePicker) a.getSupportFragmentManager().findFragmentByTag(TIME_TAG);
        if (open != null) wire(open); // still open after a dark mode change
        midnight.setOnClickListener(v -> setTime(0, 0));
        then.setOnClickListener(v -> Picker.show(a, hub, "Show after the countdown", false, l -> {
            hub.prefs.edit().putString("cdThen", l.get(0)).apply();
            refresh();
        }));
        start.setOnClickListener(v -> {
            if (hub.stage.armed()) { hub.stage.disarm(); return; }
            arm(target());
        });

        a.findViewById(R.id.pl_add).setOnClickListener(v -> Picker.show(a, hub, "Add to the playlist", true, l -> {
            List<String> all = hub.playlist();
            all.addAll(l);
            save(all);
        }));
        next.setOnClickListener(v -> hub.stage.next());
        a.dropdown(a.findViewById(R.id.pl_every), EVERY, hub.prefs.getInt("every", 2), i -> {
            hub.prefs.edit().putInt("every", i).apply();
            restart();
        });
        MaterialSwitch shuffle = a.findViewById(R.id.pl_shuffle);
        shuffle.setChecked(hub.prefs.getBoolean("shuffle", false));
        shuffle.setOnCheckedChangeListener((v, on) -> {
            if (on == hub.prefs.getBoolean("shuffle", false)) return;
            hub.prefs.edit().putBoolean("shuffle", on).apply();
            restart();
        });
        drawItems();
        refresh();
    }

    private void arm(long at) {
        int want = style;
        hub.tracks(List.of(thenRef()), (t, err) -> {
            try {
                if (err != null) throw new Exception(err);
                if (want == 0) hub.stage.arm(at, hub.panelH, hub.panelW, t);
                else hub.stage.armSequence(want - 1, at, hub.panelH, hub.panelW, t);
                a.askNotifications();
            } catch (Exception e) {
                a.message(e.getMessage());
            }
        });
    }

    /** Plays a short version of the chosen style on the screen. */
    private void preview() {
        int want = ++previews, i = style - 1, h = hub.panelH, w = hub.panelW;
        hub.background.execute(() -> {
            try {
                Show s = Ledcap.previewSequence(i, h, w);
                hub.main.post(() -> { if (want == previews) show.play(s); });
            } catch (Exception e) {
                hub.onLog("preview: " + e.getMessage());
            }
        });
    }

    private void wire(MaterialTimePicker p) { p.addOnPositiveButtonClickListener(v -> setTime(p.getHour(), p.getMinute())); }

    private int hour() { return hub.prefs.getInt("cdHour", 0); }
    private int minute() { return hub.prefs.getInt("cdMinute", 0); }
    private String thenRef() { return hub.prefs.getString("cdThen", "party:nyfireworks"); }

    private void setTime(int h, int m) {
        hub.prefs.edit().putInt("cdHour", h).putInt("cdMinute", m).apply();
        refresh();
    }

    /** The next time the clock shows the chosen time. */
    private long target() {
        Calendar c = Calendar.getInstance();
        c.set(Calendar.HOUR_OF_DAY, hour());
        c.set(Calendar.MINUTE, minute());
        c.set(Calendar.SECOND, 0);
        c.set(Calendar.MILLISECOND, 0);
        if (c.getTimeInMillis() <= System.currentTimeMillis()) c.add(Calendar.DAY_OF_MONTH, 1);
        return c.getTimeInMillis();
    }

    private void save(List<String> all) {
        hub.saveStrings("playlist", all);
        drawItems();
        restart();
        refresh();
    }

    /** Applies a change to a playlist that's playing. */
    private void restart() {
        if (!hub.stage.playing()) return;
        if (hub.playlist().isEmpty()) hub.stage.stop(); else play();
    }

    void toggle() {
        if (hub.stage.playing()) { plays++; hub.stage.stop(); return; }
        if (hub.playlist().isEmpty()) { a.message("Add some shows first."); return; }
        play();
        a.askNotifications();
        if (!hub.connected) a.message("It starts as soon as the cap is connected.");
    }

    private void play() {
        int want = ++plays;
        int every = Math.min(Math.max(hub.prefs.getInt("every", 2), 0), SECONDS.length - 1);
        hub.tracks(hub.playlist(), (t, err) -> {
            if (want != plays) return; // changed or stopped meanwhile
            try {
                if (err != null) throw new Exception(err);
                hub.stage.play(t, SECONDS[every], hub.prefs.getBoolean("shuffle", false));
            } catch (Exception e) {
                a.message(e.getMessage());
            }
        });
    }

    private void drawItems() {
        items.removeAllViews();
        List<String> all = hub.playlist();
        a.findViewById(R.id.pl_card).setVisibility(all.isEmpty() ? View.GONE : View.VISIBLE);
        for (int i = 0; i < all.size(); i++) {
            int k = i;
            View row = a.getLayoutInflater().inflate(R.layout.playlist_item, items, false);
            row.<TextView>findViewById(R.id.item_title).setText(hub.title(all.get(i)));
            View up = row.findViewById(R.id.item_up), down = row.findViewById(R.id.item_down);
            up.setEnabled(i > 0);
            down.setEnabled(i < all.size() - 1);
            up.setOnClickListener(v -> { Collections.swap(all, k, k - 1); save(all); });
            down.setOnClickListener(v -> { Collections.swap(all, k, k + 1); save(all); });
            row.findViewById(R.id.item_remove).setOnClickListener(v -> { all.remove(k); save(all); });
            items.addView(row);
        }
        lastIndex = -2;
    }

    void refresh() {
        boolean armed = hub.stage.armed(), playing = hub.stage.playing();
        long at = armed ? hub.stage.atMillis() : target();
        time.setText(hub.clock(at));
        then.setText("Then: " + hub.title(thenRef()));
        time.setEnabled(!armed);
        midnight.setEnabled(!armed);
        then.setEnabled(!armed);
        start.setText(armed ? "Cancel countdown" : "Start countdown");
        tryIt.setEnabled(!armed);
        String warm = hub.stage.warm();
        cdNote.setText(armed && !hub.connected ? "Connect the cap before then. The countdown goes to it by itself."
                : armed && !warm.isEmpty() ? "Until it starts: " + warm + " is on the cap."
                : armed && !hub.stage.note().isEmpty() ? hub.stage.note()
                : style == 0 ? "The cap counts 10…1 and reaches zero right on time. Keep the phone near it."
                : Ledcap.sequenceAbout(style - 1) + " Starts a minute before and celebrates for a minute. Until then other party shows take turns.");
        next.setVisibility(playing ? View.VISIBLE : View.GONE);
        String note = hub.stage.note(), title = hub.stage.title();
        if (playing) status.setText(!hub.connected ? "Waiting for the cap." : !note.isEmpty() ? note : title.isEmpty() ? "Starting…" : "On the cap: " + title);
        else if (hub.playlist().isEmpty()) status.setText("Add party shows, saved messages and drawings, and they take turns on the cap.");
        else status.setText(note.isEmpty() ? "Tap Play and the shows take turns." : note);
        int on = playing ? (int) hub.stage.index() : -1;
        if (on != lastIndex) {
            for (int i = 0; i < items.getChildCount(); i++) {
                items.getChildAt(i).<TextView>findViewById(R.id.item_title).setTypeface(i == on ? Typeface.DEFAULT_BOLD : Typeface.DEFAULT);
            }
            lastIndex = on;
        }
        tick();
    }

    private void tick() {
        hub.main.removeCallbacks(tick);
        boolean armed = hub.stage.armed();
        long at = armed ? hub.stage.atMillis() : target();
        if (armed) {
            long s = Math.max(0, (at - System.currentTimeMillis() + 999) / 1000);
            cdStatus.setText(at < System.currentTimeMillis() - 1000 ? "Happy New Year! 🎉" : String.format(Locale.ROOT, "%d:%02d:%02d to go", s / 3600, s / 60 % 60, s % 60));
            if (started) hub.main.postDelayed(tick, 500);
        } else {
            cdStatus.setText("Zero at " + hub.clock(at) + (DateUtils.isToday(at) ? " today" : " tomorrow"));
        }
    }

    void start() { started = true; refresh(); }
    void stop() { started = false; hub.main.removeCallbacks(tick); }
}
