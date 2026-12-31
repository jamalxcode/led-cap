package com.jamalxcode.ledcap;

import android.app.Activity;
import android.graphics.Color;
import android.graphics.drawable.GradientDrawable;
import android.view.View;
import android.widget.TextView;

import com.google.android.material.dialog.MaterialAlertDialogBuilder;
import com.google.android.material.slider.Slider;

import java.util.Locale;
import java.util.function.Consumer;

/** Any colour the cap can show, by hue, saturation and brightness. */
final class ColorDialog {
    static void show(Activity a, String start, Consumer<String> done) {
        View v = a.getLayoutInflater().inflate(R.layout.color_dialog, null);
        TextView sample = v.findViewById(R.id.color_sample);
        Slider h = v.findViewById(R.id.color_h), s = v.findViewById(R.id.color_s), b = v.findViewById(R.id.color_v);
        float[] hsv = new float[3];
        Color.colorToHSV(start.startsWith("#") ? TextRenderer.color(start) : 0xFFFF8800, hsv);
        h.setValue(hsv[0]);
        s.setValue(hsv[1]);
        b.setValue(Math.max(hsv[2], 0.2f));
        String[] hex = {""};
        Runnable draw = () -> {
            int c = Color.HSVToColor(new float[]{h.getValue(), s.getValue(), b.getValue()});
            hex[0] = String.format(Locale.ROOT, "#%06x", c & 0xFFFFFF);
            GradientDrawable d = new GradientDrawable();
            d.setCornerRadius(24);
            d.setColor(c);
            sample.setBackground(d);
            sample.setText(hex[0].toUpperCase(Locale.ROOT));
            sample.setTextColor(Color.luminance(c) > 0.4 ? Color.BLACK : Color.WHITE);
        };
        for (Slider x : new Slider[]{h, s, b}) x.addOnChangeListener((sl, val, user) -> draw.run());
        draw.run();
        new MaterialAlertDialogBuilder(a).setTitle("Custom colour").setView(v)
                .setPositiveButton("Use colour", (d, w) -> done.accept(hex[0]))
                .setNegativeButton("Cancel", null).show();
    }

    private ColorDialog() { }
}
