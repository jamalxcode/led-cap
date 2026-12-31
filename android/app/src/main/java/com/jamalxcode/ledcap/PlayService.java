package com.jamalxcode.ledcap;

import android.Manifest;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.pm.ServiceInfo;
import android.os.IBinder;
import android.os.PowerManager;
import android.util.Log;

/** Keeps the app awake with the screen off while a playlist or a countdown runs. */
public final class PlayService extends Service {
    private static final String CHANNEL = "playing", STOP = "stop";
    private static PlayService running;
    private PowerManager.WakeLock wake;

    /** Matches the service to the stage; call it on the main thread whenever the stage changes. */
    static void sync(Context c, Hub hub) {
        if (hub.active()) {
            if (running != null) running.getSystemService(NotificationManager.class).notify(1, running.notification());
            else if (c.checkSelfPermission(Manifest.permission.BLUETOOTH_CONNECT) == PackageManager.PERMISSION_GRANTED) {
                try {
                    c.startForegroundService(new Intent(c, PlayService.class));
                } catch (RuntimeException e) { // not allowed from the background; it still runs while the app is open
                    Log.w("LEDCap", "service not started", e);
                }
            }
        } else if (running != null) {
            running.stopSelf();
        }
    }

    @Override public void onCreate() {
        getSystemService(NotificationManager.class).createNotificationChannel(
                new NotificationChannel(CHANNEL, "Playlist and countdown", NotificationManager.IMPORTANCE_LOW));
        try {
            startForeground(1, notification(), ServiceInfo.FOREGROUND_SERVICE_TYPE_CONNECTED_DEVICE);
        } catch (RuntimeException e) {
            Log.w("LEDCap", "foreground refused", e);
            stopSelf();
            return;
        }
        wake = getSystemService(PowerManager.class).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "ledcap:playing");
        wake.acquire(24 * 60 * 60 * 1000L);
        running = this;
    }

    @Override public int onStartCommand(Intent i, int flags, int id) {
        Hub hub = Hub.get(this);
        if (i != null && STOP.equals(i.getAction())) {
            hub.stopAll();
        }
        if (!hub.active()) {
            stopSelf();
            return START_NOT_STICKY;
        }
        return START_STICKY; // if Android ends the app, it comes back and carries on (Hub.restore)
    }

    @Override public void onDestroy() {
        running = null;
        if (wake != null && wake.isHeld()) wake.release();
    }

    @Override public IBinder onBind(Intent i) { return null; }

    private Notification notification() {
        Hub hub = Hub.get(this);
        String title = hub.stage.playing() ? "Playlist is playing" : hub.stage.armed() ? hub.testing() ? "Testing the countdown" : "Countdown is set" : "Carrying on…", text = "";
        if (hub.stage.playing()) text = hub.stage.title();
        if (hub.stage.armed()) text = (text.isEmpty() ? "" : text + " · ") + "Zero at " + hub.clock(hub.stage.atMillis());
        if (!hub.connected) text = (text.isEmpty() ? "" : text + " · ") + "waiting for the cap";
        PendingIntent open = PendingIntent.getActivity(this, 0, new Intent(this, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP), PendingIntent.FLAG_IMMUTABLE);
        PendingIntent stop = PendingIntent.getService(this, 1, new Intent(this, PlayService.class).setAction(STOP), PendingIntent.FLAG_IMMUTABLE);
        return new Notification.Builder(this, CHANNEL)
                .setSmallIcon(R.drawable.ic_playlist).setContentTitle(title).setContentText(text)
                .setContentIntent(open).setOngoing(true).setOnlyAlertOnce(true)
                .addAction(new Notification.Action.Builder(null, "Stop", stop).build())
                .build();
    }
}
