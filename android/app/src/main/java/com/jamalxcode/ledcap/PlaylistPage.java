package com.jamalxcode.ledcap;

import android.graphics.Typeface;
import android.view.View;
import android.widget.LinearLayout;
import android.widget.TextView;

import com.google.android.material.button.MaterialButton;
import com.google.android.material.materialswitch.MaterialSwitch;
import java.util.Collections;
import java.util.List;

/** The Playlist page: shows that take turns. */
final class PlaylistPage {
    private static final String[] EVERY = {"15 seconds", "30 seconds", "1 minute", "2 minutes", "5 minutes", "10 minutes"};

    private final MainActivity a;
    private final Hub hub;
    private final TextView status;
    private final MaterialButton next;
    private final LinearLayout items;
    private int lastIndex = -2;

    PlaylistPage(MainActivity a, Hub hub) {
        this.a = a;
        this.hub = hub;
        status = a.findViewById(R.id.pl_status);
        next = a.findViewById(R.id.pl_next);
        items = a.findViewById(R.id.pl_items);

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

    private void save(List<String> all) {
        hub.saveStrings("playlist", all);
        drawItems();
        restart();
        refresh();
    }

    /** Applies a change to a playlist that's playing. */
    private void restart() {
        if (!hub.stage.playing()) return;
        if (hub.playlist().isEmpty()) hub.stopPlaying(); else play();
    }

    void toggle() {
        if (hub.stage.playing()) { hub.stopPlaying(); return; }
        if (hub.playlist().isEmpty()) { a.message("Add some shows first."); return; }
        play();
        a.askNotifications();
        if (!hub.connected) a.message("It starts as soon as the cap is connected.");
    }

    private void play() { hub.play(err -> { if (err != null) hub.message(err); }); }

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
        boolean playing = hub.stage.playing();
        next.setVisibility(playing ? View.VISIBLE : View.GONE);
        String note = hub.stage.note(), title = hub.stage.title();
        if (playing) status.setText(!hub.connected ? "Waiting for the cap." : !note.isEmpty() ? note : title.isEmpty() ? "Starting…" : "On the cap: " + title);
        else if (hub.playlist().isEmpty()) status.setText("Add shows, saved messages and drawings, and they take turns on the cap.");
        else status.setText(note.isEmpty() ? "Tap Play and the shows take turns." : note);
        int on = playing ? (int) hub.stage.index() : -1;
        if (on != lastIndex) {
            for (int i = 0; i < items.getChildCount(); i++) {
                items.getChildAt(i).<TextView>findViewById(R.id.item_title).setTypeface(i == on ? Typeface.DEFAULT_BOLD : Typeface.DEFAULT);
            }
            lastIndex = on;
        }
    }
}
