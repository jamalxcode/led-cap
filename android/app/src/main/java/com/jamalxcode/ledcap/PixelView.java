package com.jamalxcode.ledcap;

import android.annotation.SuppressLint;
import android.content.Context;
import android.util.AttributeSet;
import android.view.MotionEvent;

import com.jamalxcode.ledcap.core.ledcap.Editor;

/** The pixel editor's canvas: touch an LED to paint it. */
public final class PixelView extends LedView {
    static final int PEN = 0, ERASER = 1, FILL = 2;
    int tool = PEN, color = 0xFFFFFF;
    Runnable onEdit = () -> { };
    private Editor editor;
    private int lx, ly, finger;

    public PixelView(Context c, AttributeSet a) { super(c, a); }

    void edit(Editor e) {
        editor = e;
        show(e.pixels(), (int) e.width(), (int) e.height());
    }

    @SuppressLint("ClickableViewAccessibility")
    @Override public boolean onTouchEvent(MotionEvent e) {
        if (editor == null) return false;
        int f = e.getActionMasked() == MotionEvent.ACTION_DOWN ? 0 : Math.max(e.findPointerIndex(finger), 0);
        float cell = cell();
        if (cell <= 0) return false;
        int x = (int) Math.floor((e.getX(f) - left()) / cell), y = (int) Math.floor((e.getY(f) - top()) / cell);
        switch (e.getActionMasked()) {
            case MotionEvent.ACTION_DOWN:
                finger = e.getPointerId(0);
                getParent().requestDisallowInterceptTouchEvent(true); // drawing, not scrolling
                editor.begin();
                if (tool == FILL) editor.fill(x, y, color); else paint(x, y, x, y);
                break;
            case MotionEvent.ACTION_MOVE:
                if (tool == FILL || e.findPointerIndex(finger) < 0) return true; // a second finger doesn't draw
                paint(lx, ly, x, y);
                break;
            case MotionEvent.ACTION_UP:
            case MotionEvent.ACTION_CANCEL:
                onEdit.run();
                return true;
            default:
                return true;
        }
        lx = x;
        ly = y;
        edit(editor);
        return true;
    }

    private void paint(int x0, int y0, int x1, int y1) { editor.line(x0, y0, x1, y1, tool == ERASER ? 0 : color); }
}
