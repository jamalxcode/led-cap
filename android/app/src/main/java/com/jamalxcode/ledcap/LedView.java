package com.jamalxcode.ledcap;

import android.content.Context;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.util.AttributeSet;
import android.view.View;

import com.jamalxcode.ledcap.core.ledcap.Picture;
import com.jamalxcode.ledcap.core.ledcap.Show;

/** Shows what the cap shows: round LEDs, still or moving. */
class LedView extends View {
    /** Frames to play, each as RGBA bytes with one pixel per LED. */
    interface Frames {
        int count();
        int delay(int i);
        byte[] pixels(int i);
    }

    protected int cols = 32, rows = 16;
    protected byte[] px;
    private Frames frames;
    private int at;
    private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Runnable next = this::advance;

    LedView(Context c) { super(c); }
    public LedView(Context c, AttributeSet a) { super(c, a); }

    void show(byte[] pixels, int w, int h) {
        frames = null;
        removeCallbacks(next);
        set(pixels, w, h);
    }

    void play(Frames f, int w, int h) {
        frames = f;
        at = 0;
        set(f.pixels(0), w, h);
        schedule();
    }

    void play(Show s) {
        play(new Frames() {
            public int count() { return (int) s.previewFrames(); }
            public int delay(int i) { return (int) s.previewDelay(i); }
            public byte[] pixels(int i) { return s.previewPixels(i); }
        }, (int) s.previewWidth(), (int) s.previewHeight());
    }

    void play(Picture p, int h) {
        play(new Frames() {
            public int count() { return (int) p.frames(); }
            public int delay(int i) { return (int) p.delay(i); }
            public byte[] pixels(int i) { return p.pixels(i); }
        }, (int) p.width(), h);
    }

    private void set(byte[] pixels, int w, int h) {
        px = pixels;
        if (w != cols || h != rows) { cols = w; rows = h; requestLayout(); }
        invalidate();
    }

    private void schedule() {
        removeCallbacks(next);
        if (frames != null && frames.count() > 1 && isAttachedToWindow() && getWindowVisibility() == VISIBLE) postDelayed(next, Math.max(frames.delay(at), 20));
    }

    private void advance() {
        if (frames == null) return;
        if (isShown()) {
            at = (at + 1) % frames.count();
            px = frames.pixels(at);
            invalidate();
        }
        schedule();
    }

    @Override protected void onAttachedToWindow() { super.onAttachedToWindow(); schedule(); }
    @Override protected void onDetachedFromWindow() { removeCallbacks(next); super.onDetachedFromWindow(); }

    /** Nothing moves while the app is in the background. */
    @Override protected void onWindowVisibilityChanged(int v) { super.onWindowVisibilityChanged(v); schedule(); }

    @Override protected void onMeasure(int ws, int hs) {
        int w = MeasureSpec.getSize(ws);
        int max = (int) (260 * getResources().getDisplayMetrics().density);
        setMeasuredDimension(w, Math.min(w * rows / cols, max));
    }

    /** LED size and the left and top edges. */
    protected float cell() { return Math.min(getWidth() / (float) cols, getHeight() / (float) rows); }
    protected float left() { return (getWidth() - cell() * cols) / 2; }
    protected float top() { return (getHeight() - cell() * rows) / 2; }

    @Override protected void onDraw(Canvas c) {
        if (px == null || px.length < cols * rows * 4) return;
        c.translate(left(), top());
        draw(c, paint, px, cols, rows, cell());
    }

    private static void draw(Canvas c, Paint p, byte[] px, int w, int h, float s) {
        for (int y = 0; y < h; y++) {
            for (int x = 0; x < w; x++) {
                int i = (y * w + x) * 4;
                int v = (px[i] & 255) << 16 | (px[i + 1] & 255) << 8 | px[i + 2] & 255;
                p.setColor(0xFF000000 | (v == 0 ? 0x181818 : v));
                c.drawCircle((x + 0.5f) * s, (y + 0.5f) * s, s * 0.42f, p);
            }
        }
    }

    /** A still picture of the LEDs, for lists. */
    static Bitmap bitmap(byte[] px, int w, int h, int s) {
        Bitmap b = Bitmap.createBitmap(w * s, h * s, Bitmap.Config.ARGB_8888);
        draw(new Canvas(b), new Paint(Paint.ANTI_ALIAS_FLAG), px, w, h, s);
        return b;
    }
}
