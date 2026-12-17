package com.jamalxcode.ledcap;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/** Receives Android's installer status for an update (see Updater). */
public final class UpdateReceiver extends BroadcastReceiver {
    @Override public void onReceive(Context c, Intent i) {
        Updater.onResult(c, i);
    }
}
