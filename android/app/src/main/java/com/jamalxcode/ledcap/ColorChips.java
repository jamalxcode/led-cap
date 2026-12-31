package com.jamalxcode.ledcap;

import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.view.View;

import com.google.android.material.chip.Chip;
import com.google.android.material.chip.ChipGroup;

import java.util.function.Consumer;

/** A row of colour chips: the plain colours, rainbow if wanted, and Custom. */
final class ColorChips {
    private static final int[] SWATCHES = {0xFFFFFFFF, 0xFFFF3B30, 0xFF34C759, 0xFF0A84FF, 0xFFFFD60A, 0xFF64D2FF, 0xFFFF2D9B, 0};
    private final MainActivity a;
    private final Chip[] chips;
    private String color = "white", custom = "#ff8800";

    ColorChips(MainActivity a, ChipGroup g, boolean rainbow, Consumer<String> onPick) {
        this.a = a;
        int n = TextRenderer.COLOR_NAMES.length - (rainbow ? 0 : 1);
        chips = new Chip[n + 1];
        for (int i = 0; i <= n; i++) {
            Chip c = chips[i] = new Chip(a);
            boolean last = i == n;
            String name = last ? "custom" : TextRenderer.COLOR_NAMES[i];
            c.setText(Character.toUpperCase(name.charAt(0)) + name.substring(1) + (last ? "…" : ""));
            c.setCheckable(true);
            c.setCheckedIconVisible(true);
            c.setChipIcon(swatch(last ? 0xFFFF8800 : SWATCHES[i]));
            c.setChipIconVisible(true);
            c.setId(View.generateViewId());
            c.setOnClickListener(v -> {
                if (!last) { select(name); onPick.accept(name); return; }
                select(color); // stays as it was until a colour is chosen
                ColorDialog.show(a, custom, hex -> { select(hex); onPick.accept(hex); });
            });
            g.addView(c);
        }
        select(color);
    }

    void select(String c) {
        color = c;
        int at = chips.length - 1;
        for (int i = 0; i < chips.length - 1; i++) if (TextRenderer.COLOR_NAMES[i].equals(c)) at = i;
        if (c.startsWith("#")) {
            custom = c;
            chips[chips.length - 1].setChipIcon(swatch(TextRenderer.color(c)));
        }
        chips[at].setChecked(true);
    }

    /** A round swatch; 0 is a rainbow. */
    private Drawable swatch(int c) {
        GradientDrawable d = c == 0
                ? new GradientDrawable(GradientDrawable.Orientation.LEFT_RIGHT, new int[]{0xFFFF3B30, 0xFFFFD60A, 0xFF34C759, 0xFF0A84FF, 0xFFAF52DE})
                : new GradientDrawable();
        d.setShape(GradientDrawable.OVAL);
        if (c != 0) d.setColor(c);
        d.setStroke(a.dp(1), 0x40808080);
        d.setSize(a.dp(18), a.dp(18));
        return d;
    }
}
