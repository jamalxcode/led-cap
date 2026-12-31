package com.jamalxcode.ledcap;

import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Rect;
import android.graphics.Typeface;
import android.icu.text.BreakIterator;
import android.text.Layout;
import android.text.SpannableString;
import android.text.Spanned;
import android.text.StaticLayout;
import android.text.TextPaint;
import android.text.style.ForegroundColorSpan;

import com.jamalxcode.ledcap.core.ledcap.Image;
import com.jamalxcode.ledcap.core.ledcap.Ledcap;

import java.util.List;

/** Draws text with Android's own fonts (colour emoji, Arabic, every script), then hands the bitmap to Go. */
final class TextRenderer {
    /** Longer messages don't fit the cap, and drawing them would run out of memory. */
    private static final int MAX = 300;
    static final String[] COLOR_NAMES = {"white", "red", "green", "blue", "yellow", "cyan", "magenta", "rainbow"};
    private static final int[] COLORS = {Color.WHITE, Color.RED, Color.GREEN, Color.BLUE, Color.YELLOW, Color.CYAN, Color.MAGENTA};
    private static final int[] RAINBOW = {Color.RED, Color.YELLOW, Color.GREEN, Color.CYAN, Color.BLUE, Color.MAGENTA};

    /** The colour a name or #RRGGBB stands for (white for rainbow). */
    static int color(String name) {
        for (int i = 0; i < COLORS.length; i++) if (COLOR_NAMES[i].equals(name)) return COLORS[i];
        try { return name.startsWith("#") ? Color.parseColor(name) : Color.WHITE; } catch (IllegalArgumentException e) { return Color.WHITE; }
    }

    static Image render(String text, String color, List<String> words, boolean bold, int height, int panelW) throws Exception {
        text = text.replace('\n', ' ');
        if (text.length() > MAX) text = text.substring(0, Character.isHighSurrogate(text.charAt(MAX - 1)) ? MAX - 1 : MAX);
        if (text.isEmpty()) text = " ";
        TextPaint p = new TextPaint(TextPaint.ANTI_ALIAS_FLAG);
        p.setTypeface(bold ? Typeface.DEFAULT_BOLD : Typeface.DEFAULT);
        p.setTextSize(height * 1.05f);
        Rect cap = new Rect();
        p.getTextBounds("H", 0, 1, cap);
        float textW = p.measureText(text);
        int w = Math.max((int) Math.ceil(textW) + 2, panelW);
        float x = textW + 2 < panelW ? (panelW - textW) / 2f : 1f;
        float baseline = Math.round((height + cap.height()) / 2f);

        Bitmap bm = Bitmap.createBitmap(w, height, Bitmap.Config.ARGB_8888);
        Canvas c = new Canvas(bm);
        c.drawColor(Color.BLACK);
        StringBuilder used = new StringBuilder(color);
        for (String s : words) used.append(',').append(s);
        if (!"rainbow".equals(color) && words.stream().allMatch(String::isEmpty)) {
            p.setColor(color(color));
            c.drawText(text, x, baseline, p); // emoji keep their own colours
        } else {
            // Colour spans keep joined scripts such as Arabic joined.
            StaticLayout l = StaticLayout.Builder.obtain(spans(text, color, words), 0, text.length(), p, (int) Math.ceil(textW) + 1)
                    .setMaxLines(1).setIncludePad(false).setAlignment(Layout.Alignment.ALIGN_NORMAL).build();
            c.translate(x, baseline - l.getLineBaseline(0));
            l.draw(c);
        }

        int[] px = new int[w * height];
        bm.getPixels(px, 0, w, 0, 0, w, height);
        bm.recycle();
        byte[] rgba = new byte[px.length * 4];
        for (int i = 0; i < px.length; i++) {
            int v = px[i];
            rgba[i * 4] = (byte) (v >> 16);
            rgba[i * 4 + 1] = (byte) (v >> 8);
            rgba[i * 4 + 2] = (byte) v;
            rgba[i * 4 + 3] = (byte) 255;
        }
        return Ledcap.textFromColors(rgba, w, height, used.toString());
    }

    private static SpannableString spans(String text, String color, List<String> words) {
        SpannableString s = new SpannableString(text);
        BreakIterator it = BreakIterator.getCharacterInstance();
        it.setText(text);
        int word = -1, k = 0;
        boolean in = false;
        for (int a = it.first(), b = it.next(); b != BreakIterator.DONE; a = b, b = it.next()) {
            if (text.substring(a, b).trim().isEmpty()) { in = false; continue; }
            if (!in) { word++; in = true; }
            String col = word < words.size() && !words.get(word).isEmpty() ? words.get(word) : color;
            int v = "rainbow".equals(col) ? RAINBOW[k % RAINBOW.length] : color(col);
            k++;
            s.setSpan(new ForegroundColorSpan(v), a, b, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
        }
        return s;
    }

    private TextRenderer() { }
}
