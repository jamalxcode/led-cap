package com.jamalxcode.ledcap;

import android.text.format.DateFormat;
import android.text.format.DateUtils;
import android.view.View;
import android.widget.GridLayout;
import android.widget.TextView;

import com.google.android.material.button.MaterialButton;
import com.google.android.material.card.MaterialCardView;
import com.google.android.material.timepicker.MaterialTimePicker;
import com.google.android.material.timepicker.TimeFormat;
import com.jamalxcode.ledcap.core.ledcap.Ledcap;
import com.jamalxcode.ledcap.core.ledcap.Show;

import java.util.Calendar;
import java.util.Locale;

/** The Count 27 page: the New Year countdowns, timed to the clock or as a test right away. */
final class CountPage {
    private static final String TIME_TAG = "time";

    private final MainActivity a;
    private final Hub hub;
    private final TextView status, note;
    private final MaterialButton go, more, time, midnight, then;
    private final View options;
    private final MaterialCardView[] tiles; // by style: 0 is the plain 10…1, then the sequences
    private int style, previews;
    private boolean started;
    private final Runnable tick = this::tick;

    CountPage(MainActivity a, Hub hub) {
        this.a = a;
        this.hub = hub;
        status = a.findViewById(R.id.cd_status);
        note = a.findViewById(R.id.cd_note);
        time = a.findViewById(R.id.cd_time);
        midnight = a.findViewById(R.id.cd_midnight);
        then = a.findViewById(R.id.cd_then);
        go = a.findViewById(R.id.cd_go);
        more = a.findViewById(R.id.cd_more);
        options = a.findViewById(R.id.cd_options);

        tiles = new MaterialCardView[(int) Ledcap.sequenceCount() + 1];
        style = Math.min(Math.max(hub.prefs.getInt("cdStyle", 1), 0), tiles.length - 1);
        GridLayout grid = a.findViewById(R.id.cd_tiles);
        for (int k = 1; k <= tiles.length; k++) {
            int i = k % tiles.length; // the plain one comes last
            MaterialCardView t = (MaterialCardView) a.getLayoutInflater().inflate(R.layout.count_tile, grid, false);
            t.<TextView>findViewById(R.id.tile_title).setText(name(i));
            t.setOnClickListener(v -> choose(i));
            t.findViewById(R.id.tile_test).setOnClickListener(v -> test(i));
            GridLayout.LayoutParams lp = new GridLayout.LayoutParams(GridLayout.spec(GridLayout.UNDEFINED), GridLayout.spec(GridLayout.UNDEFINED, 1f));
            lp.width = 0;
            lp.setMargins(a.dp(4), a.dp(4), a.dp(4), a.dp(4));
            grid.addView(t, lp);
            tiles[i] = t;
        }
        preview();

        go.setOnClickListener(v -> toggle());
        more.setOnClickListener(v -> {
            hub.prefs.edit().putBoolean("cdMore", options.getVisibility() != View.VISIBLE).apply();
            refresh();
        });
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
        refresh();
    }

    private static String name(int style) {
        return style == 0 ? "🔟 Just 10…1" : Ledcap.sequenceIcon(style - 1) + " " + Ledcap.sequenceTitle(style - 1);
    }

    private void choose(int i) {
        style = i;
        hub.prefs.edit().putInt("cdStyle", i).apply();
        if (hub.stage.armed() && hub.testing()) {
            hub.restyle(i);
        } else if (hub.stage.armed()) { // use it at once if there's still time
            if (hub.stage.atMillis() - System.currentTimeMillis() < Ledcap.sequenceLeadMillis()) a.message("It has started, so the new choice is for next time.");
            else arm(hub.stage.atMillis(), i, false);
        }
        refresh();
    }

    /** The big button: set the countdown, or stop what's running. */
    private void toggle() {
        if (hub.stage.armed()) hub.disarm(); else arm(target(), style, false);
    }

    /** The play button on a tile: this countdown now, without touching the one for midnight. */
    private void test(int i) {
        if (testing(i)) { hub.disarm(); return; }
        if (!hub.connected) { a.message("Connect the cap first, then test."); return; }
        if (hub.stage.armed() && !hub.testing() && hub.stage.atMillis() - System.currentTimeMillis() < (testSeconds(i) + 90) * 1000L) {
            a.message("The real countdown is about to start.");
            return;
        }
        arm((System.currentTimeMillis() + testSeconds(i) * 1000L) / 1000 * 1000, i, true);
    }

    private boolean testing(int i) { return hub.stage.armed() && hub.testing() && hub.prefs.getInt("armedStyle", -1) == i; }

    /** Long enough to send the show; a sequence also counts down a whole minute. */
    private static int testSeconds(int style) { return style == 0 ? 20 : 75; }

    private void arm(long at, int which, boolean testing) {
        hub.arm(at, which, testing, err -> { if (err == null) a.askNotifications(); else hub.message(err); });
    }

    /** Plays a short version of every countdown on its tile. */
    void preview() {
        int want = ++previews, h = hub.panelH, w = hub.panelW;
        for (int i = 0; i < tiles.length; i++) {
            int k = i;
            hub.background.execute(() -> {
                if (want != previews) return;
                try {
                    Show s = Ledcap.previewSequence(k - 1, h, w);
                    hub.main.post(() -> { if (want == previews) tiles[k].<LedView>findViewById(R.id.tile_led).play(s); });
                } catch (Exception e) {
                    hub.onLog("preview: " + e.getMessage());
                }
            });
        }
    }

    private void wire(MaterialTimePicker p) { p.addOnPositiveButtonClickListener(v -> setTime(p.getHour(), p.getMinute())); }

    private int hour() { return hub.prefs.getInt("cdHour", 0); }
    private int minute() { return hub.prefs.getInt("cdMinute", 0); }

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

    void refresh() {
        boolean armed = hub.stage.armed(), testing = armed && hub.testing(), real = armed && !testing;
        for (int i = 0; i < tiles.length; i++) {
            tiles[i].setChecked(i == style);
            MaterialButton b = tiles[i].findViewById(R.id.tile_test);
            boolean on = testing(i);
            b.setIconResource(on ? R.drawable.ic_stop : R.drawable.ic_play);
            b.setContentDescription((on ? "Stop testing " : "Test now: ") + name(i));
        }
        long at = target();
        go.setText(testing ? "Stop test" : armed ? "Cancel countdown" : hour() == 0 && minute() == 0 ? "Start for midnight" : "Start for " + hub.clock(at));
        go.setIconResource(armed ? R.drawable.ic_stop : R.drawable.ic_timer);
        boolean open = hub.prefs.getBoolean("cdMore", false);
        options.setVisibility(open ? View.VISIBLE : View.GONE);
        more.setText(open ? "Less" : "More");
        time.setText("Zero at " + hub.clock(real ? hub.stage.atMillis() : at));
        then.setText("Then: " + hub.title(hub.afterRef()));
        time.setEnabled(!armed);
        midnight.setEnabled(!armed);
        then.setEnabled(!armed);
        String warm = hub.stage.warm(), state = hub.stage.note();
        String keeps = testing && hub.realAt() > 0 ? " Your countdown for " + hub.clock(hub.realAt()) + " stays set." : "";
        String about = style == 0 ? "The cap counts 10…1 and reaches zero right on time." : Ledcap.sequenceAbout(style - 1);
        note.setText(armed && !hub.connected ? "Connect the cap before then. The countdown goes to it by itself."
                : testing ? (!warm.isEmpty() ? "Starting soon." : state.isEmpty() ? "Getting ready." : state + ".") + keeps
                : armed && !warm.isEmpty() ? "Other shows play until it starts."
                : armed && !state.isEmpty() ? state
                : style == 0 ? about + " Tap ▶ to test."
                : about + " Tap ▶ to test.");
        tick();
    }

    private void tick() {
        hub.main.removeCallbacks(tick);
        long now = System.currentTimeMillis();
        if (hub.stage.armed()) {
            long at = hub.stage.atMillis(), s = Math.max(0, (at - now + 999) / 1000);
            String what = (hub.testing() ? "Test: " : "") + name(hub.prefs.getInt("armedStyle", style));
            status.setText(at < now - 1000 ? "Happy New Year! 🎉" : what + "\n" + String.format(Locale.ROOT, "%d:%02d:%02d to go", s / 3600, s / 60 % 60, s % 60));
            if (started) hub.main.postDelayed(tick, 500);
        } else {
            long at = target();
            status.setText(name(style) + "\nZero at " + hub.clock(at) + (DateUtils.isToday(at) ? " today" : hour() == 0 ? " tonight" : " tomorrow"));
        }
    }

    void start() { started = true; refresh(); }
    void stop() { started = false; hub.main.removeCallbacks(tick); }
}
