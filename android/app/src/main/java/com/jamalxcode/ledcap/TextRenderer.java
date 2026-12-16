package com.jamalxcode.ledcap;

import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.Rect;
import android.graphics.Typeface;
import android.icu.text.BreakIterator;

import com.jamalxcode.ledcap.core.ledcap.Image;
import com.jamalxcode.ledcap.core.ledcap.Ledcap;

/** Draws text with Android's own fonts (colour emoji, Arabic, every script), then hands the bitmap to Go. */
final class TextRenderer {
    static final String[] COLOR_NAMES = {"white", "red", "green", "blue", "yellow", "cyan", "magenta", "rainbow"};
    private static final int[] COLORS = {Color.WHITE, Color.RED, Color.GREEN, Color.BLUE, Color.YELLOW, Color.CYAN, Color.MAGENTA};
    private static final int[] RAINBOW = {Color.RED, Color.YELLOW, Color.GREEN, Color.CYAN, Color.BLUE, Color.MAGENTA};

    static Image render(String text, int colorIndex, boolean bold, int height, int panelW) throws Exception {
        if (text.isEmpty()) text = " ";
        Paint p = new Paint(Paint.ANTI_ALIAS_FLAG);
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
        if (colorIndex >= COLORS.length) { // rainbow: one colour per character
            BreakIterator it = BreakIterator.getCharacterInstance();
            it.setText(text);
            int k = 0;
            for (int start = it.first(), end = it.next(); end != BreakIterator.DONE; start = end, end = it.next()) {
                String g = text.substring(start, end);
                p.setColor(RAINBOW[k % RAINBOW.length]);
                c.drawText(g, x, baseline, p);
                x += p.measureText(g);
                if (!g.trim().isEmpty()) k++;
            }
        } else {
            p.setColor(COLORS[colorIndex]);
            c.drawText(text, x, baseline, p); // emoji keep their own colours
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
        return Ledcap.textFromRGBA(rgba, w, height);
    }

    private TextRenderer() { }
}
