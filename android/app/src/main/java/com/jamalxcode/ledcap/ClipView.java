package com.jamalxcode.ledcap;

import android.content.Context;
import android.graphics.Bitmap;
import android.graphics.Rect;
import android.util.AttributeSet;
import android.widget.ImageView;

/** A small moving picture of a show. One clock turns the pages of all of them, see {@link #turn}. */
public final class ClipView extends androidx.appcompat.widget.AppCompatImageView {
    private static final Rect seen = new Rect();
    private Bitmap[] clip;

    public ClipView(Context c, AttributeSet a) {
        super(c, a);
        setScaleType(ImageView.ScaleType.FIT_CENTER);
    }

    void set(Bitmap[] b) {
        clip = b;
        setImageBitmap(b[0]);
    }

    /** Shows picture n, if anyone can see it. */
    void turn(int n) {
        if (clip != null && clip.length > 1 && getGlobalVisibleRect(seen)) setImageBitmap(clip[n % clip.length]);
    }
}
