package com.jamalxcode.ledcap;

import android.annotation.SuppressLint;
import android.bluetooth.BluetoothAdapter;
import android.bluetooth.BluetoothDevice;
import android.bluetooth.BluetoothGatt;
import android.bluetooth.BluetoothGattCallback;
import android.bluetooth.BluetoothGattCharacteristic;
import android.bluetooth.BluetoothGattDescriptor;
import android.bluetooth.BluetoothGattService;
import android.bluetooth.BluetoothManager;
import android.bluetooth.BluetoothProfile;
import android.bluetooth.BluetoothStatusCodes;
import android.bluetooth.le.BluetoothLeScanner;
import android.bluetooth.le.ScanCallback;
import android.bluetooth.le.ScanResult;
import android.bluetooth.le.ScanSettings;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.SharedPreferences;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.util.SparseArray;

import com.jamalxcode.ledcap.core.ledcap.Cap;
import com.jamalxcode.ledcap.core.ledcap.Ledcap;
import com.jamalxcode.ledcap.core.ledcap.Panel;
import com.jamalxcode.ledcap.core.ledcap.Writer;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.concurrent.Semaphore;
import java.util.concurrent.TimeUnit;

/**
 * Finds the cap, connects, and moves bytes. Everything the bytes mean lives in the Go core
 * ({@link Cap}); this class only does Android Bluetooth.
 */
@SuppressLint({"MissingPermission", "UnspecifiedRegisterReceiverFlag"}) // MainActivity asks for BLUETOOTH_SCAN / BLUETOOTH_CONNECT first
final class BleCap {
    /** A cap seen while scanning. */
    static final class Found {
        BluetoothDevice device;
        String name;
        Panel panel;
        String address() { return device.getAddress(); }
    }

    /** Everything except onLog is called on the main thread. */
    interface Listener {
        void onStatus(String text);
        void onChoose(List<Found> caps); // answer with choose() or disconnect()
        void onConnected(String name, Panel panel);
        void onLost(); // reconnecting by itself
        void onDisconnected(String why);
        void onLog(String line);
    }

    private static final UUID SERVICE = UUID.fromString("0000fff0-0000-1000-8000-00805f9b34fb");
    private static final UUID CHAR = UUID.fromString("0000fff1-0000-1000-8000-00805f9b34fb");
    private static final UUID CCCD = UUID.fromString("00002902-0000-1000-8000-00805f9b34fb");

    private final Context ctx;
    private final Listener listener;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final SharedPreferences prefs;
    private final Map<String, Found> found = new LinkedHashMap<>();
    private BluetoothLeScanner scanner;
    private ScanCallback scanCb;
    private Found current;
    private boolean want, choosing, reconnecting, retried;
    private int tries; // reconnect attempts since the connection was lost
    private Link link;
    private Cap cap;
    private final Runnable decide = this::decide, timeout = this::timeout, reopen = this::reopen, lookedEnough = () -> lost(0);

    BleCap(Context ctx, SharedPreferences prefs, Listener listener) {
        this.ctx = ctx.getApplicationContext();
        this.prefs = prefs;
        this.listener = listener;
        this.ctx.registerReceiver(new BroadcastReceiver() {
            @Override public void onReceive(Context c, Intent i) {
                int st = i.getIntExtra(BluetoothAdapter.EXTRA_STATE, -1);
                if (st == BluetoothAdapter.STATE_OFF && scanCb != null && !reconnecting) { // switched off while searching
                    disconnect();
                    listener.onDisconnected(OFF);
                    return;
                }
                if (!want || current == null) return;
                if (st == BluetoothAdapter.STATE_OFF) { if (cap != null || reconnecting) lost(5000); else if (link != null) closed(link, -5); }
                if (st == BluetoothAdapter.STATE_ON && reconnecting) reopen();
            }
        }, new IntentFilter(BluetoothAdapter.ACTION_STATE_CHANGED));
    }

    private static final String OFF = "Bluetooth is off. Turn it on and try again.";

    Cap cap() { return cap; }

    private BluetoothAdapter adapter() {
        BluetoothManager bm = ctx.getSystemService(BluetoothManager.class);
        BluetoothAdapter ad = bm == null ? null : bm.getAdapter();
        return ad != null && ad.isEnabled() ? ad : null;
    }

    // ---- finding a cap (main thread)

    /** Connects to the remembered cap, or the only one around; with choose it always asks. */
    void connect(boolean choose) {
        disconnect();
        BluetoothAdapter ad = adapter();
        scanner = ad == null ? null : ad.getBluetoothLeScanner();
        if (scanner == null) {
            listener.onDisconnected(OFF);
            return;
        }
        want = true;
        choosing = choose;
        found.clear();
        listener.onStatus("Searching for the cap…");
        ScanCallback cb = new ScanCallback() {
            @Override public void onScanResult(int type, ScanResult r) {
                if (this == scanCb) seen(r);
            }

            @Override public void onScanFailed(int code) {
                if (this != scanCb) return;
                stopScan();
                want = false;
                listener.onDisconnected(code == SCAN_FAILED_SCANNING_TOO_FREQUENTLY
                        ? "Android limits how often an app may search. Wait half a minute and try again."
                        : "The Bluetooth search failed (" + code + "). Switch Bluetooth off and on, then try again.");
            }
        };
        scanCb = cb;
        try {
            scanner.startScan(null, new ScanSettings.Builder().setScanMode(ScanSettings.SCAN_MODE_LOW_LATENCY).build(), cb);
        } catch (RuntimeException e) { // Bluetooth was switched off, or the permission taken away, just now
            disconnect();
            listener.onDisconnected("Couldn't search for the cap: " + e.getMessage());
            return;
        }
        main.postDelayed(timeout, 12000);
    }

    private void seen(ScanResult r) {
        String n = r.getScanRecord() != null ? r.getScanRecord().getDeviceName() : null;
        if (n == null) n = r.getDevice().getName();
        if (n == null || !(n.startsWith("iLed") || n.startsWith("CoolLED"))) return;
        Found f = found.get(r.getDevice().getAddress());
        boolean first = found.isEmpty();
        if (f == null) {
            f = new Found();
            f.device = r.getDevice();
            found.put(f.address(), f);
        }
        f.name = n;
        SparseArray<byte[]> md = r.getScanRecord() == null ? null : r.getScanRecord().getManufacturerSpecificData();
        if (md != null && md.size() > 0) {
            Panel p = Ledcap.parsePanel(md.valueAt(0));
            if (p != null) f.panel = p;
        }
        if (!choosing && f.address().equals(prefs.getString("cap", ""))) choose(f);
        else if (first) main.postDelayed(decide, 2500); // give other caps a moment to show up
    }

    private void decide() {
        stopScan();
        List<Found> all = new ArrayList<>(found.values());
        if (!choosing && all.size() == 1 && prefs.getString("cap", "").isEmpty()) choose(all.get(0));
        else listener.onChoose(all);
    }

    private void timeout() {
        stopScan();
        want = false;
        listener.onDisconnected("No cap found. Is it on, and is the CoolLED1248 app closed?");
    }

    private void stopScan() {
        main.removeCallbacks(timeout);
        main.removeCallbacks(decide);
        main.removeCallbacks(lookedEnough);
        if (scanner != null && scanCb != null) {
            try { scanner.stopScan(scanCb); } catch (Exception ignored) { }
        }
        scanCb = null;
    }

    /** Connects to this cap and remembers it. */
    void choose(Found f) {
        stopScan();
        want = true;
        retried = false;
        current = f;
        prefs.edit().putString("cap", f.address()).putString("capName", f.name).apply();
        listener.onStatus("Connecting to " + f.name + "…");
        open(false);
    }

    /** Goes back to the remembered cap without searching, and keeps trying. False if there is none. */
    boolean resume() {
        String address = prefs.getString("cap", ""), name = prefs.getString("capName", "");
        BluetoothManager bm = ctx.getSystemService(BluetoothManager.class);
        BluetoothAdapter ad = bm == null ? null : bm.getAdapter();
        if (ad == null || name.isEmpty() || !BluetoothAdapter.checkBluetoothAddress(address)) return false;
        disconnect();
        current = new Found();
        current.device = ad.getRemoteDevice(address);
        current.name = name;
        want = true;
        lost(0);
        return true;
    }

    // ---- the connection (main thread)

    private void open(boolean whenever) {
        drop();
        Link l = link = new Link();
        // whenever: Android waits, without a time limit, until the cap is back in range
        try {
            l.gatt = current.device.connectGatt(ctx, whenever, l, BluetoothDevice.TRANSPORT_LE);
        } catch (RuntimeException e) { // the permission was taken away
            listener.onLog("connecting failed: " + e.getMessage());
        }
        if (l.gatt == null) closed(l, -1);
        else main.postDelayed(l.stuck, whenever ? 60000 : reconnecting ? 10000 : 15000);
    }

    /** Lets go of the current connection, if any. Whatever still waits for the cap fails at once. */
    private void drop() {
        main.removeCallbacks(reopen);
        Cap k = cap;
        cap = null;
        if (k != null) k.abort();
        Link l = link;
        link = null;
        if (l != null) l.close();
    }

    void disconnect() {
        want = reconnecting = false;
        stopScan();
        drop();
    }

    private void lost(int delay) {
        if (!reconnecting) tries = 0;
        reconnecting = true;
        stopScan();
        drop();
        listener.onLost();
        main.postDelayed(reopen, delay);
    }

    private void reopen() {
        main.removeCallbacks(reopen);
        if (!want || current == null || cap != null) return;
        if (adapter() == null) { main.postDelayed(reopen, 5000); return; }
        // Reconnecting takes turns: a direct try is quick when the cap is near; waiting
        // for it costs little battery when it isn't; and searching helps when Android has
        // forgotten the cap, for example after Bluetooth was switched off and on.
        int turn = reconnecting ? tries++ % 3 : 0;
        if (turn == 2) look(); else open(turn == 1);
    }

    /** Searches for the lost cap, then connects. */
    private void look() {
        BluetoothLeScanner sc = adapter().getBluetoothLeScanner();
        if (sc == null) { lost(2000); return; }
        ScanCallback cb = new ScanCallback() {
            @Override public void onScanResult(int type, ScanResult r) {
                if (this != scanCb || !r.getDevice().getAddress().equals(current.address())) return;
                stopScan();
                current.device = r.getDevice();
                open(false);
            }
            @Override public void onScanFailed(int code) { if (this == scanCb) lost(5000); }
        };
        scanner = sc;
        scanCb = cb;
        main.postDelayed(lookedEnough, 10000);
        try {
            sc.startScan(null, new ScanSettings.Builder().setScanMode(ScanSettings.SCAN_MODE_LOW_LATENCY).build(), cb);
        } catch (RuntimeException e) {
            lost(5000);
        }
    }

    private void closed(Link l, int status) {
        if (l != link) return; // an old connection
        if (cap != null) { lost(300); return; }
        if (reconnecting) { lost(2000); return; }
        drop();
        if (!retried) { // Android often fails the first try for no reason
            retried = true;
            main.postDelayed(reopen, 600);
            return;
        }
        want = false;
        listener.onDisconnected("Couldn't connect to the cap (" + status + "). Switch it off and on, then try again.");
    }

    private void notACap(Link l) {
        if (l != link) return;
        disconnect();
        prefs.edit().remove("cap").apply();
        listener.onDisconnected("This device has no FFF0/FFF1 service. Is it a CoolLED cap?");
    }

    private void ready(Link l) {
        if (l != link || !want || cap != null) return;
        main.removeCallbacks(l.stuck);
        Cap k = Ledcap.newCap(current.name, l, Math.min(l.mtu - 3, 180));
        k.setDeadListener(why -> main.post(() -> {
            if (l != link) return;
            listener.onLog("the cap stopped answering: " + why);
            closed(l, -2);
        }));
        k.setLogger(listener::onLog);
        l.cap = cap = k;
        reconnecting = false;
        listener.onConnected(current.name, current.panel);
    }

    /** One connection attempt with its own state, so nothing from an old one can leak into the next. */
    private final class Link extends BluetoothGattCallback implements Writer {
        volatile BluetoothGatt gatt;
        volatile BluetoothGattCharacteristic ch;
        volatile Cap cap;
        volatile int mtu = 23;
        private volatile boolean closed;
        private volatile int writeStatus;
        private final Semaphore writeDone = new Semaphore(0);
        /** Runs if connecting, or a step after it, takes too long. */
        final Runnable stuck = () -> { listener.onLog("no connection yet, trying again"); BleCap.this.closed(this, -3); };
        /** Goes on without a bigger packet size if the phone never answers about it. */
        private final Runnable noMtu = this::discover;
        private boolean discovering;

        private void discover() {
            synchronized (this) {
                if (closed || discovering) return;
                discovering = true;
            }
            main.removeCallbacks(noMtu);
            BluetoothGatt g = gatt;
            if (g == null || !g.discoverServices()) fail(-4);
        }

        void close() {
            closed = true;
            main.removeCallbacks(stuck);
            main.removeCallbacks(noMtu);
            writeStatus = -1;
            writeDone.release();
            BluetoothGatt g = gatt;
            if (g != null) {
                g.disconnect();
                g.close();
            }
        }

        private void fail(int status) {
            writeStatus = -1;
            writeDone.release();
            main.post(() -> BleCap.this.closed(this, status));
        }

        @Override public void onConnectionStateChange(BluetoothGatt g, int status, int state) {
            if (closed) return;
            gatt = g; // this can arrive before connectGatt returns
            if (state == BluetoothProfile.STATE_CONNECTED) {
                main.post(() -> { // the steps up to ready() get this long together
                    main.removeCallbacks(stuck);
                    if (this == link) main.postDelayed(stuck, 10000);
                });
                if (g.requestMtu(185)) main.postDelayed(noMtu, 3000); else discover();
            } else if (state == BluetoothProfile.STATE_DISCONNECTED) {
                fail(status);
            }
        }

        @Override public void onMtuChanged(BluetoothGatt g, int newMtu, int status) {
            if (status == BluetoothGatt.GATT_SUCCESS) mtu = newMtu;
            discover(); // once: the cap may change the size again later
        }

        @Override public void onServicesDiscovered(BluetoothGatt g, int status) {
            if (closed) return;
            if (status != BluetoothGatt.GATT_SUCCESS) { fail(status); return; }
            BluetoothGattService svc = g.getService(SERVICE);
            BluetoothGattCharacteristic c = svc == null ? null : svc.getCharacteristic(CHAR);
            if (c == null) { main.post(() -> notACap(this)); return; }
            ch = c;
            g.setCharacteristicNotification(c, true);
            BluetoothGattDescriptor d = c.getDescriptor(CCCD);
            if (d == null) { main.post(() -> ready(this)); return; }
            if (!subscribe(g, d)) fail(-4);
        }

        @SuppressWarnings("deprecation")
        private boolean subscribe(BluetoothGatt g, BluetoothGattDescriptor d) {
            if (Build.VERSION.SDK_INT >= 33) {
                return g.writeDescriptor(d, BluetoothGattDescriptor.ENABLE_NOTIFICATION_VALUE) == BluetoothStatusCodes.SUCCESS;
            }
            d.setValue(BluetoothGattDescriptor.ENABLE_NOTIFICATION_VALUE);
            return g.writeDescriptor(d);
        }

        @Override public void onDescriptorWrite(BluetoothGatt g, BluetoothGattDescriptor d, int status) {
            if (status != BluetoothGatt.GATT_SUCCESS) listener.onLog("asking for replies failed (" + status + ")");
            main.post(() -> ready(this));
        }

        @Override public void onCharacteristicWrite(BluetoothGatt g, BluetoothGattCharacteristic c, int status) {
            writeStatus = status;
            writeDone.release();
        }

        @Override public void onCharacteristicChanged(BluetoothGatt g, BluetoothGattCharacteristic c, byte[] value) {
            Cap k = cap;
            if (k != null && !closed) k.onNotify(value);
        }

        @SuppressWarnings("deprecation")
        @Override public void onCharacteristicChanged(BluetoothGatt g, BluetoothGattCharacteristic c) {
            Cap k = cap;
            if (Build.VERSION.SDK_INT < 33 && k != null && !closed) k.onNotify(c.getValue());
        }

        /** Called by the Go core on a background thread: one GATT write, waiting for Android to finish it. */
        @SuppressWarnings("deprecation")
        @Override public void writeChunk(byte[] b, boolean withResponse) throws Exception {
            BluetoothGatt g = gatt;
            BluetoothGattCharacteristic c = ch;
            if (closed || g == null || c == null) throw new Exception("not connected");
            if (withResponse && (c.getProperties() & BluetoothGattCharacteristic.PROPERTY_WRITE) == 0) {
                throw new Exception("write-with-response not supported by the cap");
            }
            int type = withResponse ? BluetoothGattCharacteristic.WRITE_TYPE_DEFAULT
                                    : BluetoothGattCharacteristic.WRITE_TYPE_NO_RESPONSE;
            writeDone.drainPermits();
            for (int attempt = 0; ; attempt++) {
                if (closed) throw new Exception("not connected");
                boolean queued;
                if (Build.VERSION.SDK_INT >= 33) {
                    queued = g.writeCharacteristic(c, b, type) == BluetoothStatusCodes.SUCCESS;
                } else {
                    c.setWriteType(type);
                    c.setValue(b);
                    queued = g.writeCharacteristic(c);
                }
                if (queued) break;
                if (attempt > 50) throw new Exception("Bluetooth is busy");
                Thread.sleep(10); // Android's GATT queue is full; try again
            }
            if (!writeDone.tryAcquire(3, TimeUnit.SECONDS)) throw new Exception("write timed out");
            if (closed) throw new Exception("not connected");
            if (writeStatus != BluetoothGatt.GATT_SUCCESS) throw new Exception("write failed (status " + writeStatus + ")");
        }
    }
}
