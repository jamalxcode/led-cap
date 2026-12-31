package com.jamalxcode.ledcap;

import android.text.InputType;
import android.view.View;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.TextView;

import com.google.android.material.button.MaterialButton;
import com.google.android.material.button.MaterialButtonToggleGroup;
import com.google.android.material.dialog.MaterialAlertDialogBuilder;
import com.google.android.material.slider.Slider;
import com.jamalxcode.ledcap.core.ledcap.Drawings;
import com.jamalxcode.ledcap.core.ledcap.Ledcap;
import com.jamalxcode.ledcap.core.ledcap.Show;

/** The Draw half of the Picture page: a pixel editor for pictures and short animations. */
final class DrawPage {
    private final MainActivity a;
    private final Hub hub;
    private final PixelView view;
    private final TextView name, frame, delayLabel;
    private final MaterialButton play;
    private final Slider delay;
    private boolean playing;

    DrawPage(MainActivity a, Hub hub) {
        this.a = a;
        this.hub = hub;
        view = a.findViewById(R.id.draw_view);
        name = a.findViewById(R.id.draw_name);
        frame = a.findViewById(R.id.frame_label);
        delayLabel = a.findViewById(R.id.delay_label);
        delay = a.findViewById(R.id.draw_delay);
        play = a.findViewById(R.id.frame_play);
        view.onEdit = this::update;

        MaterialButtonToggleGroup tools = a.findViewById(R.id.draw_tools);
        tools.addOnButtonCheckedListener((g, id, on) -> {
            if (on) view.tool = id == R.id.tool_erase ? PixelView.ERASER : id == R.id.tool_fill ? PixelView.FILL : PixelView.PEN;
        });
        tools.check(R.id.tool_pen);
        new ColorChips(a, a.findViewById(R.id.draw_colors), false, c -> {
            view.color = TextRenderer.color(c) & 0xFFFFFF;
            hub.prefs.edit().putString("drawColor", c).apply();
            if (view.tool == PixelView.ERASER) tools.check(R.id.tool_pen);
        }).select(hub.prefs.getString("drawColor", "red"));
        view.color = TextRenderer.color(hub.prefs.getString("drawColor", "red")) & 0xFFFFFF;

        on(R.id.draw_undo, () -> { if (!hub.editor.undo()) a.message("Nothing to undo."); });
        on(R.id.draw_left, () -> hub.editor.shift(-1, 0));
        on(R.id.draw_right, () -> hub.editor.shift(1, 0));
        on(R.id.draw_up, () -> hub.editor.shift(0, -1));
        on(R.id.draw_down, () -> hub.editor.shift(0, 1));
        on(R.id.draw_clear, () -> hub.editor.clear());
        on(R.id.frame_prev, () -> hub.editor.select(hub.editor.current() - 1));
        on(R.id.frame_next, () -> hub.editor.select(hub.editor.current() + 1));
        on(R.id.frame_del, () -> hub.editor.deleteFrame());
        on(R.id.frame_add, () -> {
            try { hub.editor.addFrame(); } catch (Exception e) { a.message(e.getMessage()); }
        });
        play.setOnClickListener(v -> {
            playing = !playing;
            if (playing) { view.play(show()); play.setText("Stop"); } else update();
        });
        delay.addOnChangeListener((s, v, user) -> {
            if (user) hub.editor.setDelay((long) v);
            delayLabel.setText("Each frame shows for " + (int) v + " ms");
        });
        a.findViewById(R.id.draw_new).setOnClickListener(v -> {
            Runnable fresh = () -> { hub.editor = Ledcap.newEditor(hub.panelH, hub.panelW); hub.drawingName = ""; update(); };
            new MaterialAlertDialogBuilder(a).setTitle("Start a new drawing?").setMessage("Changes you haven't saved are lost.")
                    .setPositiveButton("New drawing", (d, w) -> fresh.run()).setNegativeButton("Cancel", null).show();
        });
        a.findViewById(R.id.draw_save).setOnClickListener(v -> save());
        a.findViewById(R.id.draw_open).setOnClickListener(v -> open());
        update();
    }

    private void on(int id, Runnable r) { a.findViewById(id).setOnClickListener(v -> { r.run(); update(); }); }

    Show show() { return hub.editor.show(hub.panelH, hub.panelW); }

    void update() {
        playing = false;
        play.setText("Play");
        view.edit(hub.editor);
        long n = hub.editor.frames();
        frame.setText("Frame " + (hub.editor.current() + 1) + " of " + n);
        a.findViewById(R.id.frame_prev).setEnabled(hub.editor.current() > 0);
        a.findViewById(R.id.frame_next).setEnabled(hub.editor.current() < n - 1);
        play.setEnabled(n > 1);
        name.setText(hub.drawingName.isEmpty() ? "New drawing. Drag to paint." : hub.drawingName);
        delay.setValue(Math.min(Math.max(Math.round(hub.editor.delay() / 50f) * 50, 50), 1000));
        delayLabel.setText("Each frame shows for " + hub.editor.delay() + " ms");
    }

    private void save() {
        EditText e = new EditText(a);
        e.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
        e.setHint("Name");
        e.setText(hub.drawingName);
        FrameLayout box = new FrameLayout(a);
        box.setPadding(a.dp(24), a.dp(8), a.dp(24), 0);
        box.addView(e);
        new MaterialAlertDialogBuilder(a).setTitle("Save drawing").setView(box)
                .setPositiveButton("Save", (d, w) -> {
                    String n = e.getText().toString().trim();
                    Drawings all = hub.drawings();
                    for (long i = all.size() + 1; n.isEmpty(); i++) if (all.find("Drawing " + i) < 0) n = "Drawing " + i;
                    String to = n;
                    if (all.find(n) < 0 || n.equals(hub.drawingName)) { store(all, n); return; }
                    new MaterialAlertDialogBuilder(a).setTitle("Replace “" + n + "”?").setMessage("There's already a drawing with this name.")
                            .setPositiveButton("Replace", (x, y) -> store(all, to)).setNegativeButton("Cancel", null).show();
                }).setNegativeButton("Cancel", null).show();
    }

    private void store(Drawings all, String n) {
        all.put(n, hub.editor);
        hub.saveDrawings(all);
        hub.drawingName = n;
        update();
        a.message("Saved. You can add it to the playlist.");
    }

    private void open() {
        Drawings all = hub.drawings();
        if (all.size() == 0) { a.message("No saved drawings yet."); return; }
        String[] names = new String[(int) all.size()];
        for (int i = 0; i < names.length; i++) names[i] = all.name(i);
        int[] pick = {0};
        new MaterialAlertDialogBuilder(a).setTitle("Open drawing")
                .setSingleChoiceItems(names, 0, (d, i) -> pick[0] = i)
                .setPositiveButton("Open", (d, w) -> {
                    hub.editor = all.edit(pick[0], hub.panelH, hub.panelW);
                    hub.drawingName = names[pick[0]];
                    update();
                })
                .setNegativeButton("Cancel", null)
                .setNeutralButton("Delete", (d, w) -> new MaterialAlertDialogBuilder(a)
                        .setTitle("Delete “" + names[pick[0]] + "”?")
                        .setPositiveButton("Delete", (x, y) -> { all.delete(pick[0]); hub.saveDrawings(all); a.message("Deleted"); })
                        .setNegativeButton("Cancel", null).show())
                .show();
    }
}
