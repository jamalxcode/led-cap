package com.jamalxcode.ledcap;

import android.app.Activity;
import android.app.PendingIntent;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageInstaller;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Handler;
import android.os.Looper;
import android.provider.Settings;
import android.widget.LinearLayout;
import android.widget.TextView;

import androidx.appcompat.app.AlertDialog;

import com.google.android.material.dialog.MaterialAlertDialogBuilder;
import com.google.android.material.progressindicator.CircularProgressIndicator;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.file.Files;
import java.security.MessageDigest;
import java.util.Locale;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicBoolean;

/**
 * "Check for updates": the app's only network code, run only when the user taps
 * the button. It reads the public release list of jamalxcode/led-cap on GitHub,
 * downloads LEDCap.apk from there, checks it against the published SHA-256 and
 * that it is this app, then hands it to Android's installer, which asks the
 * user to confirm. Nothing about the user or the cap is sent.
 */
final class Updater {
    static final String LATEST = "https://api.github.com/repos/jamalxcode/led-cap/releases/latest";
    static final String PREFIX = "https://github.com/jamalxcode/led-cap/releases/download/";
    static final String APK = "LEDCap.apk", SUM = "LEDCap.apk.sha256";
    static final String ACTION_DONE = "com.jamalxcode.ledcap.UPDATE_DONE";

    private final Activity a;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final ExecutorService net = Executors.newSingleThreadExecutor();
    private final AtomicBoolean busy = new AtomicBoolean();

    Updater(Activity a) { this.a = a; }

    static String currentVersion(Activity a) {
        try {
            return a.getPackageManager().getPackageInfo(a.getPackageName(), 0).versionName;
        } catch (PackageManager.NameNotFoundException e) {
            return "?";
        }
    }

    private static final class Release { String version, notes, apkUrl, sumUrl; }

    void check() {
        if (!busy.compareAndSet(false, true)) return;
        AlertDialog p = spinner("Checking for updates…");
        net.execute(() -> {
            try {
                Release r = latest();
                String mine = currentVersion(a);
                main.post(() -> {
                    p.dismiss();
                    busy.set(false);
                    if (!newer(r.version, mine)) {
                        info("No update", "You have the latest version (" + mine + ").");
                    } else {
                        offer(r, mine);
                    }
                });
            } catch (Exception e) {
                fail(p, "Couldn't check for updates: " + e.getMessage());
            }
        });
    }

    private void offer(Release r, String mine) {
        String notes = r.notes == null ? "" : r.notes.replace("**", "").replace("`", "").trim();
        if (notes.length() > 600) notes = notes.substring(0, 600) + "…";
        new MaterialAlertDialogBuilder(a)
                .setTitle("Update LED Cap")
                .setMessage("Version " + r.version + " is available (you have " + mine + ").\n\n" + notes)
                .setPositiveButton("Update", (d, w) -> install(r))
                .setNegativeButton("Later", null)
                .show();
    }

    private void install(Release r) {
        if (!a.getPackageManager().canRequestPackageInstalls()) {
            new MaterialAlertDialogBuilder(a)
                    .setTitle("Allow updates")
                    .setMessage("Android needs your OK for LED Cap to install its own updates. Turn on \"Allow from this source\" for LED Cap, come back and tap Update again.")
                    .setPositiveButton("Open settings", (d, w) -> a.startActivity(new Intent(
                            Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:" + a.getPackageName()))))
                    .setNegativeButton("Cancel", null)
                    .show();
            return;
        }
        if (!busy.compareAndSet(false, true)) return;
        AlertDialog p = spinner("Downloading " + r.version + "…");
        net.execute(() -> {
            try {
                if (r.apkUrl == null || r.sumUrl == null) throw new Exception("release " + r.version + " has no Android download yet");
                String want = new String(get(r.sumUrl, 4096), "UTF-8").trim().split("\\s+")[0].toLowerCase(Locale.ROOT);
                if (want.length() != 64) throw new Exception("the published checksum is malformed");
                byte[] apk = get(r.apkUrl, 200 << 20);
                if (!hex(MessageDigest.getInstance("SHA-256").digest(apk)).equals(want))
                    throw new Exception("the download doesn't match its published checksum, so it was not installed");
                File f = new File(a.getCacheDir(), "update.apk");
                try (OutputStream o = new FileOutputStream(f)) { o.write(apk); }
                PackageInfo pi = a.getPackageManager().getPackageArchiveInfo(f.getPath(), 0);
                if (pi == null || !a.getPackageName().equals(pi.packageName))
                    throw new Exception("the download isn't LED Cap");
                main.post(() -> ((TextView) p.findViewById(android.R.id.text1)).setText("Installing…"));
                commit(f);
                main.post(() -> { p.dismiss(); busy.set(false); });
            } catch (Exception e) {
                fail(p, "Update failed: " + e.getMessage());
            }
        });
    }

    /** Hands the APK to Android; it asks the user, checks the signature and restarts the app. */
    private void commit(File f) throws Exception {
        PackageInstaller pi = a.getPackageManager().getPackageInstaller();
        PackageInstaller.SessionParams sp = new PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL);
        sp.setAppPackageName(a.getPackageName());
        sp.setSize(f.length());
        int id = pi.createSession(sp);
        try (PackageInstaller.Session s = pi.openSession(id)) {
            try (OutputStream o = s.openWrite("base.apk", 0, f.length())) {
                Files.copy(f.toPath(), o);
                s.fsync(o);
            }
            Intent done = new Intent(ACTION_DONE).setPackage(a.getPackageName());
            PendingIntent cb = PendingIntent.getBroadcast(a, id, done,
                    PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_MUTABLE);
            s.commit(cb.getIntentSender());
        }
    }

    /** Called with the installer's answer (see UpdateReceiver). */
    static void onResult(android.content.Context c, Intent i) {
        int st = i.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE);
        if (st == PackageInstaller.STATUS_PENDING_USER_ACTION) {
            Intent confirm = i.getParcelableExtra(Intent.EXTRA_INTENT, Intent.class);
            if (confirm != null) {
                confirm.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
                c.startActivity(confirm);
            }
        } else if (st != PackageInstaller.STATUS_SUCCESS) {
            String m = i.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE);
            android.widget.Toast.makeText(c, "Update not installed" + (m != null ? ": " + m : ""), android.widget.Toast.LENGTH_LONG).show();
        }
    }

    private Release latest() throws Exception {
        JSONObject j = new JSONObject(new String(get(LATEST, 1 << 20), "UTF-8"));
        Release r = new Release();
        String tag = j.getString("tag_name");
        r.version = tag.startsWith("v") ? tag.substring(1) : tag;
        if (parse(r.version) == null) throw new Exception("the latest release has an odd version " + tag);
        r.notes = j.optString("body", "");
        JSONArray as = j.optJSONArray("assets");
        for (int k = 0; as != null && k < as.length(); k++) {
            JSONObject o = as.getJSONObject(k);
            String url = o.optString("browser_download_url", "");
            if (!url.startsWith(PREFIX)) continue;
            if (APK.equals(o.optString("name"))) r.apkUrl = url;
            if (SUM.equals(o.optString("name"))) r.sumUrl = url;
        }
        return r;
    }

    private static byte[] get(String url, int limit) throws Exception {
        URL u = new URL(url);
        for (int hops = 0; hops < 5; hops++) {
            HttpURLConnection c = (HttpURLConnection) u.openConnection();
            c.setConnectTimeout(15000);
            c.setReadTimeout(60000);
            c.setInstanceFollowRedirects(false);
            c.setRequestProperty("User-Agent", "led-cap-updater");
            int code = c.getResponseCode();
            if (code / 100 == 3) {
                URL next = new URL(u, c.getHeaderField("Location"));
                c.disconnect();
                if (!"https".equals(next.getProtocol())) throw new Exception("insecure redirect");
                u = next;
                continue;
            }
            if (code != 200) throw new Exception("GitHub answered " + code);
            try (InputStream in = c.getInputStream()) {
                ByteArrayOutputStream out = new ByteArrayOutputStream();
                byte[] buf = new byte[64 * 1024];
                int n;
                while ((n = in.read(buf)) > 0) {
                    out.write(buf, 0, n);
                    if (out.size() > limit) throw new Exception("download is too large");
                }
                return out.toByteArray();
            } finally {
                c.disconnect();
            }
        }
        throw new Exception("too many redirects");
    }

    static boolean newer(String a, String b) {
        int[] va = parse(a), vb = parse(b);
        if (va == null || vb == null) return false;
        for (int i = 0; i < 3; i++) if (va[i] != vb[i]) return va[i] > vb[i];
        return false;
    }

    static int[] parse(String v) {
        if (v == null) return null;
        String[] p = v.startsWith("v") ? v.substring(1).split("\\.") : v.split("\\.");
        if (p.length < 1 || p.length > 3) return null;
        int[] out = new int[3];
        try {
            for (int i = 0; i < p.length; i++) {
                out[i] = Integer.parseInt(p[i]);
                if (out[i] < 0) return null;
            }
        } catch (NumberFormatException e) {
            return null;
        }
        return out;
    }

    private static String hex(byte[] b) {
        StringBuilder s = new StringBuilder();
        for (byte x : b) s.append(String.format("%02x", x));
        return s.toString();
    }

    /** A small "working…" dialog with a Material progress spinner. */
    private AlertDialog spinner(String msg) {
        float d = a.getResources().getDisplayMetrics().density;
        LinearLayout row = new LinearLayout(a);
        row.setGravity(android.view.Gravity.CENTER_VERTICAL);
        row.setPadding((int) (24 * d), (int) (24 * d), (int) (24 * d), (int) (8 * d));
        CircularProgressIndicator spin = new CircularProgressIndicator(a);
        spin.setIndeterminate(true);
        TextView t = new TextView(a);
        t.setId(android.R.id.text1);
        t.setText(msg);
        t.setPadding((int) (20 * d), 0, 0, 0);
        row.addView(spin);
        row.addView(t);
        AlertDialog p = new MaterialAlertDialogBuilder(a).setView(row).setCancelable(false).create();
        p.show();
        return p;
    }

    private void info(String title, String msg) {
        new MaterialAlertDialogBuilder(a).setTitle(title).setMessage(msg).setPositiveButton("OK", null).show();
    }

    private void fail(AlertDialog p, String msg) {
        main.post(() -> { p.dismiss(); busy.set(false); info("Update", msg); });
    }
}
