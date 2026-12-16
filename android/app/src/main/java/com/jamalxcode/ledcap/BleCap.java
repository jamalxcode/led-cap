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
import android.bluetooth.le.BluetoothLeScanner;
import android.bluetooth.le.ScanCallback;
import android.bluetooth.le.ScanResult;
import android.bluetooth.le.ScanSettings;
import android.content.Context;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.util.SparseArray;

import com.jamalxcode.ledcap.core.ledcap.Cap;
import com.jamalxcode.ledcap.core.ledcap.Ledcap;
import com.jamalxcode.ledcap.core.ledcap.Panel;
import com.jamalxcode.ledcap.core.ledcap.Writer;

import java.util.UUID;
import java.util.concurrent.Semaphore;
import java.util.concurrent.TimeUnit;

/**
 * Finds the cap, connects, and moves bytes. Everything the bytes mean lives in the Go core
 * ({@link Cap}); this class only does Android Bluetooth.
 */
@SuppressLint("MissingPermission") // MainActivity asks for BLUETOOTH_SCAN / BLUETOOTH_CONNECT first
final class BleCap implements Writer {
    interface Listener {
        void onStatus(String text);
        void onConnected(String name, Panel panel);
        void onDisconnected(String why);
        void onLog(String line);
    }

    private static final UUID SERVICE = UUID.fromString("0000fff0-0000-1000-8000-00805f9b34fb");
    private static final UUID CHAR = UUID.fromString("0000fff1-0000-1000-8000-00805f9b34fb");
    private static final UUID CCCD = UUID.fromString("00002902-0000-1000-8000-00805f9b34fb");

    private final Context ctx;
    private final Listener listener;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final Semaphore writeDone = new Semaphore(0);
    private volatile int writeStatus;

    private BluetoothLeScanner scanner;
    private ScanCallback scanCb;
    private BluetoothGatt gatt;
    private BluetoothGattCharacteristic ch;
    private String name = "";
    private Panel panel;
    private int mtu = 23;
    private volatile Cap cap;

    BleCap(Context ctx, Listener listener) {
        this.ctx = ctx.getApplicationContext();
        this.listener = listener;
    }

    Cap cap() { return cap; }

    boolean connected() { return cap != null; }

    void connect() {
        BluetoothManager bm = ctx.getSystemService(BluetoothManager.class);
        BluetoothAdapter ad = bm == null ? null : bm.getAdapter();
        if (ad == null || !ad.isEnabled()) {
            listener.onDisconnected("Bluetooth is off. Turn it on and try again.");
            return;
        }
        scanner = ad.getBluetoothLeScanner();
        listener.onStatus("Searching for the cap…");
        scanCb = new ScanCallback() {
            @Override public void onScanResult(int type, ScanResult r) {
                String n = r.getScanRecord() != null ? r.getScanRecord().getDeviceName() : null;
                if (n == null) n = r.getDevice().getName();
                if (n == null || !(n.startsWith("iLed") || n.startsWith("CoolLED"))) return;
                stopScan();
                name = n;
                panel = null;
                SparseArray<byte[]> md = r.getScanRecord().getManufacturerSpecificData();
                if (md != null && md.size() > 0) panel = Ledcap.parsePanel(md.valueAt(0));
                listener.onStatus("Connecting to " + n + "…");
                gatt = r.getDevice().connectGatt(ctx, false, gattCb, BluetoothDevice.TRANSPORT_LE);
            }

            @Override public void onScanFailed(int code) {
                listener.onDisconnected("Bluetooth scan failed (" + code + ")");
            }
        };
        ScanSettings s = new ScanSettings.Builder().setScanMode(ScanSettings.SCAN_MODE_LOW_LATENCY).build();
        scanner.startScan(null, s, scanCb);
        main.postDelayed(() -> {
            if (scanCb != null && gatt == null) {
                stopScan();
                listener.onDisconnected("No cap found. Is it on, and is the CoolLED1248 app closed?");
            }
        }, 12000);
    }

    private void stopScan() {
        if (scanner != null && scanCb != null) {
            try { scanner.stopScan(scanCb); } catch (Exception ignored) { }
        }
        scanCb = null;
    }

    void disconnect() {
        stopScan();
        cap = null;
        if (gatt != null) {
            gatt.disconnect();
            gatt.close();
            gatt = null;
        }
    }

    private final BluetoothGattCallback gattCb = new BluetoothGattCallback() {
        @Override public void onConnectionStateChange(BluetoothGatt g, int status, int state) {
            if (state == BluetoothProfile.STATE_CONNECTED) {
                g.requestMtu(185);
            } else if (state == BluetoothProfile.STATE_DISCONNECTED) {
                boolean was = cap != null;
                cap = null;
                g.close();
                if (g == gatt) gatt = null;
                writeStatus = -1;
                writeDone.release();
                listener.onDisconnected(was ? "Connection lost. Connect again." : "Couldn't connect (" + status + ")");
            }
        }

        @Override public void onMtuChanged(BluetoothGatt g, int newMtu, int status) {
            if (status == BluetoothGatt.GATT_SUCCESS) mtu = newMtu;
            g.discoverServices();
        }

        @Override public void onServicesDiscovered(BluetoothGatt g, int status) {
            BluetoothGattService svc = g.getService(SERVICE);
            ch = svc == null ? null : svc.getCharacteristic(CHAR);
            if (ch == null) {
                listener.onDisconnected("This device has no FFF0/FFF1 service — not a CoolLED cap?");
                disconnect();
                return;
            }
            g.setCharacteristicNotification(ch, true);
            BluetoothGattDescriptor d = ch.getDescriptor(CCCD);
            if (d == null) { ready(); return; }
            if (Build.VERSION.SDK_INT >= 33) {
                g.writeDescriptor(d, BluetoothGattDescriptor.ENABLE_NOTIFICATION_VALUE);
            } else {
                d.setValue(BluetoothGattDescriptor.ENABLE_NOTIFICATION_VALUE);
                g.writeDescriptor(d);
            }
        }

        @Override public void onDescriptorWrite(BluetoothGatt g, BluetoothGattDescriptor d, int status) {
            ready();
        }

        @Override public void onCharacteristicWrite(BluetoothGatt g, BluetoothGattCharacteristic c, int status) {
            writeStatus = status;
            writeDone.release();
        }

        @Override public void onCharacteristicChanged(BluetoothGatt g, BluetoothGattCharacteristic c, byte[] value) {
            Cap k = cap;
            if (k != null) k.onNotify(value);
        }

        @SuppressWarnings("deprecation")
        @Override public void onCharacteristicChanged(BluetoothGatt g, BluetoothGattCharacteristic c) {
            if (Build.VERSION.SDK_INT < 33) {
                Cap k = cap;
                if (k != null) k.onNotify(c.getValue());
            }
        }
    };

    private void ready() {
        Cap k = Ledcap.newCap(name, this, Math.min(mtu - 3, 180));
        k.setLogger(listener::onLog);
        cap = k;
        listener.onConnected(name, panel);
    }

    /** Called by the Go core on a background thread: one GATT write, waiting for Android to finish it. */
    @SuppressWarnings("deprecation")
    @Override public void writeChunk(byte[] b, boolean withResponse) throws Exception {
        BluetoothGatt g = gatt;
        BluetoothGattCharacteristic c = ch;
        if (g == null || c == null) throw new Exception("not connected");
        int props = c.getProperties();
        if (withResponse && (props & BluetoothGattCharacteristic.PROPERTY_WRITE) == 0) {
            throw new Exception("write-with-response not supported by the cap");
        }
        int type = withResponse ? BluetoothGattCharacteristic.WRITE_TYPE_DEFAULT
                                : BluetoothGattCharacteristic.WRITE_TYPE_NO_RESPONSE;
        writeDone.drainPermits();
        for (int attempt = 0; ; attempt++) {
            boolean queued;
            if (Build.VERSION.SDK_INT >= 33) {
                queued = g.writeCharacteristic(c, b, type) == BluetoothGatt.GATT_SUCCESS;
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
        if (writeStatus != BluetoothGatt.GATT_SUCCESS) throw new Exception("write failed (status " + writeStatus + ")");
    }
}
